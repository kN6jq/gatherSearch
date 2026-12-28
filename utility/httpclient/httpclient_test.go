package httpclient

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kN6jq/gatherSearch/internal/consts"
)

func TestGetNonOKSkipsJSONParse(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("<html>blocked</html>"))
	}))
	defer ts.Close()

	var out map[string]any
	resp, err := Get(context.Background(), ts.URL+"/search?key=secret-token", &out)
	if err != nil {
		t.Fatalf("非 200 响应不应因 JSON 解析失败返回错误: %v", err)
	}
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("期望状态码 403，实际 %d", resp.StatusCode)
	}
}

func TestGetErrorRedactsQuery(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	url := ts.URL + "/api/search?key=secret-token"
	ts.Close()

	// 请求失败路径
	if _, err := Get(context.Background(), url, nil); err == nil {
		t.Fatalf("请求已关闭服务应返回错误")
	} else if strings.Contains(err.Error(), "key=") || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("错误信息泄露了查询参数: %v", err)
	} else if !strings.Contains(err.Error(), "/api/search") {
		t.Fatalf("错误信息应保留接口路径: %v", err)
	}

	// 200 但响应不是 JSON 的解析失败路径
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("not-json"))
	}))
	defer bad.Close()
	var out map[string]any
	if _, err := Get(context.Background(), bad.URL+"/api/search?key=secret-token", &out); err == nil {
		t.Fatalf("非 JSON 响应应返回解析错误")
	} else if strings.Contains(err.Error(), "key=") || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("解析错误信息泄露了查询参数: %v", err)
	}
}

func TestGetReusesConnection(t *testing.T) {
	var newConns int32
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	ts.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			atomic.AddInt32(&newConns, 1)
		}
	}
	ts.Start()
	defer ts.Close()

	for i := 0; i < 2; i++ {
		var out map[string]any
		if _, err := Get(context.Background(), ts.URL+"/ping", &out); err != nil {
			t.Fatalf("第 %d 次请求失败: %v", i+1, err)
		}
	}
	if got := atomic.LoadInt32(&newConns); got != 1 {
		t.Fatalf("期望复用 1 条连接，实际新建 %d 条", got)
	}
}

func TestPostJSONSendsJSONBody(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("应使用 POST，实际 %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("Content-Type 应为 application/json，实际 %s", ct)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("请求体不是合法 JSON: %v", err)
		}
		if body["query"] != "demo" {
			t.Errorf("请求体字段不符: %v", body)
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success"}`))
	}))
	defer ts.Close()

	var out map[string]any
	resp, err := PostJSON(context.Background(), ts.URL+"/api/data/", map[string]any{"query": "demo"}, &out)
	if err != nil {
		t.Fatalf("PostJSON 失败: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("期望状态码 200，实际 %d", resp.StatusCode)
	}
}

func TestRequestTimeout(t *testing.T) {
	oldTimeout := requestTimeout
	requestTimeout = 100 * time.Millisecond
	defer func() { requestTimeout = oldTimeout }()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	start := time.Now()
	var out map[string]any
	_, err := Get(context.Background(), ts.URL+"/slow?key=tok-abc123", &out)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("超时请求应返回错误")
	}
	if elapsed > 400*time.Millisecond {
		t.Fatalf("请求未按设定超时返回，耗时 %v", elapsed)
	}
	if strings.Contains(err.Error(), "key=") || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("超时错误泄露了查询参数: %v", err)
	}
}

func restoreRequestInterval(t *testing.T) {
	t.Helper()
	old := limiter.interval
	t.Cleanup(func() { SetRequestInterval(old) })
}

func TestRequestIntervalSpacesConcurrentRequests(t *testing.T) {
	restoreRequestInterval(t)
	SetRequestInterval(80 * time.Millisecond)

	var (
		mu         sync.Mutex
		timestamps []time.Time
	)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		timestamps = append(timestamps, time.Now())
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	start := time.Now()
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var out map[string]any
			if _, err := Get(context.Background(), ts.URL+"/ping", &out); err != nil {
				t.Errorf("请求失败: %v", err)
			}
		}()
	}
	wg.Wait()

	if elapsed := time.Since(start); elapsed < 140*time.Millisecond {
		t.Fatalf("3 个并发请求未按 80ms 间隔错开，总耗时仅 %v", elapsed)
	}
	mu.Lock()
	sort.Slice(timestamps, func(i, j int) bool { return timestamps[i].Before(timestamps[j]) })
	mu.Unlock()
	for i := 1; i < len(timestamps); i++ {
		if gap := timestamps[i].Sub(timestamps[i-1]); gap < 60*time.Millisecond {
			t.Fatalf("第 %d/%d 次请求间隔过短: %v", i, i+1, gap)
		}
	}
}

func TestRequestIntervalRespectsContextCancel(t *testing.T) {
	restoreRequestInterval(t)
	SetRequestInterval(5 * time.Second)

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	var out map[string]any
	if _, err := Get(context.Background(), ts.URL+"/first", &out); err != nil {
		t.Fatalf("首次请求失败: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	start := time.Now()
	if _, err := Get(ctx, ts.URL+"/second", &out); err == nil {
		t.Fatal("等待限速时间片时 context 已取消，应返回错误")
	}
	if elapsed := time.Since(start); elapsed > 200*time.Millisecond {
		t.Fatalf("context 取消未及时中断等待，耗时 %v", elapsed)
	}
}

func TestThrottleCooldownAppliesRetryAfter(t *testing.T) {
	restoreRequestInterval(t)
	SetRequestInterval(0)

	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&calls, 1) == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer ts.Close()

	var out map[string]any
	resp, err := Get(context.Background(), ts.URL+"/limited?key=secret-token", &out)
	if err != nil {
		t.Fatalf("首次请求返回 429 不应视为网络错误: %v", err)
	}
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("期望状态码 429，实际 %d", resp.StatusCode)
	}

	start := time.Now()
	if _, err := Get(context.Background(), ts.URL+"/limited", &out); err != nil {
		t.Fatalf("冷却后请求失败: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 900*time.Millisecond {
		t.Fatalf("未按 Retry-After 冷却，等待仅 %v", elapsed)
	}
}

func TestParseRetryAfter(t *testing.T) {
	fallback := 10 * time.Second
	cases := []struct {
		header string
		want   time.Duration
	}{
		{"", fallback},
		{"3", 3 * time.Second},
		{"0", fallback},
		{"abc", fallback},
		{"1000", maxCooldown},
	}
	for _, c := range cases {
		if got := parseRetryAfter(c.header, fallback); got != c.want {
			t.Errorf("parseRetryAfter(%q)=%v, want %v", c.header, got, c.want)
		}
	}
	date := time.Now().Add(5 * time.Second).UTC().Format(http.TimeFormat)
	got := parseRetryAfter(date, fallback)
	if got < 3*time.Second || got > 6*time.Second {
		t.Errorf("HTTP 日期格式解析异常: %v", got)
	}
	if consts.RequestInterval <= 0 || consts.RateLimitCooldown <= 0 {
		t.Errorf("限速默认常量必须大于 0")
	}
}
