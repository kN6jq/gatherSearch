package fofa

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/output"
)

func TestBuildRequestURL(t *testing.T) {
	s := New(&model.FofaConfig{URL: "https://fofa.info/api/v1/search/all", Token: "k+1&x=2"}, nil)
	query := `domain="example.com" && title="中文"`
	search := base64.StdEncoding.EncodeToString([]byte(query))
	raw := s.buildRequestURL(search, 2, 100)

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("URL 解析失败: %v", err)
	}
	q := u.Query()
	if got := q["full"]; len(got) != 1 || got[0] != "false" {
		t.Errorf("full 参数应仅有一个且为 false，实际 %v", got)
	}
	if strings.Count(raw, "full=") != 1 {
		t.Errorf("URL 中 full 参数重复: %s", raw)
	}
	if got := q.Get("fields"); got != "domain,host,title,ip,port" {
		t.Errorf("fields 不符: %q", got)
	}
	if got := q.Get("key"); got != "k+1&x=2" {
		t.Errorf("key 未正确转义: %q", got)
	}
	if q.Get("page") != "2" || q.Get("size") != "100" {
		t.Errorf("page/size 不符: %s", raw)
	}
	decoded, err := base64.StdEncoding.DecodeString(q.Get("qbase64"))
	if err != nil || string(decoded) != query {
		t.Errorf("qbase64 解码不符: err=%v decoded=%q", err, decoded)
	}
}

func TestApplyTimeRange(t *testing.T) {
	ctx := context.Background()
	s := New(&model.FofaConfig{TimeRange: "last_week"}, nil)

	got := s.applyTimeRange(ctx, `domain="example.com"`)
	if !strings.HasPrefix(got, `(domain="example.com") && after="`) || !strings.HasSuffix(got, `"`) {
		t.Errorf("时间条件拼接不符: %q", got)
	}
	for _, q := range []string{
		`domain="a.com" && after="2024-01-01"`,
		`domain="a.com" && after='2024-01-01'`,
		`domain="a.com" && before=2024-01-01`,
		`domain="a.com" && after = "2024-01-01"`,
	} {
		if got := s.applyTimeRange(ctx, q); got != q {
			t.Errorf("已含时间条件不应改写: %q -> %q", q, got)
		}
	}
	if empty := s.applyTimeRange(ctx, ""); !strings.HasPrefix(empty, `after="`) {
		t.Errorf("空查询应只返回时间条件: %q", empty)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("创建管道失败: %v", err)
	}
	old := os.Stdout
	os.Stdout = w
	defer func() {
		os.Stdout = old
		_ = r.Close()
	}()
	fn()
	_ = w.Close()
	data, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("读取 stdout 失败: %v", err)
	}
	return string(data)
}

func TestSearchTableHeaderOnlyWithRows(t *testing.T) {
	oldDelay := requestDelay
	requestDelay = 0
	defer func() { requestDelay = oldDelay }()

	t.Run("无结果不输出表头", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"size":0,"results":[]}`))
		}))
		defer ts.Close()

		got := captureStdout(t, func() {
			svc := New(&model.FofaConfig{URL: ts.URL, Token: "secret-key", Size: 10}, output.New())
			if err := svc.Search(context.Background(), "example.com", filepath.Join(t.TempDir(), "fofa.xlsx")); err != nil {
				t.Errorf("Search 失败: %v", err)
			}
		})
		if strings.Contains(got, "域名") || strings.Contains(got, "+---") {
			t.Fatalf("无结果时应不输出表头: %q", got)
		}
	})

	t.Run("有结果才输出表头且首页只请求一次", func(t *testing.T) {
		ip := fmt.Sprintf("192.0.2.%d", 10)
		var calls int
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			if r.URL.Query().Get("size") != "100" {
				t.Errorf("探针应按 pageSize 请求首页，实际 size=%s", r.URL.Query().Get("size"))
			}
			_, _ = fmt.Fprintf(w, `{"size":1,"results":[[%q,%q,%q,%q,"80"]]}`, "example.com", "host.example.com", "Title", ip)
		}))
		defer ts.Close()

		filename := filepath.Join(t.TempDir(), "fofa.xlsx")
		out := output.New()
		defer out.CloseJSONFile(filename)
		svc := New(&model.FofaConfig{URL: ts.URL, Token: "secret-key", Size: 10}, out)
		got := captureStdout(t, func() {
			if err := svc.Search(context.Background(), "example.com", filename); err != nil {
				t.Errorf("Search 失败: %v", err)
			}
		})
		if strings.Count(got, "域名") != 1 || countTableBorders(got) != 3 {
			t.Fatalf("应仅输出一次表头与上下边框: %q", got)
		}
		if !strings.Contains(got, "example.com") {
			t.Fatalf("结果行未输出: %q", got)
		}
		if calls != 1 {
			t.Fatalf("首页数据应复用探针结果，期望 1 次请求，实际 %d 次", calls)
		}
	})
}

func countTableBorders(s string) int {
	n := 0
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(line, "+---") {
			n++
		}
	}
	return n
}
