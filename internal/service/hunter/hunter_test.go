package hunter

import (
	"context"
	"encoding/base64"
	"encoding/json"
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
	cfg := &model.HunterConfig{
		URL:       "https://hunter.qianxin.com/openApi/search",
		Key:       "k+1&x=2",
		IsWeb:     3,
		TimeRange: "year",
	}
	s := New(cfg, nil)
	searchData := base64.RawURLEncoding.EncodeToString([]byte(`ip="1.1.1.1"`))
	raw := s.buildRequestURL(searchData, 3, 100)

	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("URL 解析失败: %v", err)
	}
	q := u.Query()
	if got := q.Get("api-key"); got != "k+1&x=2" {
		t.Errorf("api-key 未正确转义: %q", got)
	}
	if got := q.Get("search"); got != searchData {
		t.Errorf("search 不符: %q", got)
	}
	if q.Get("page") != "3" || q.Get("page_size") != "100" || q.Get("is_web") != "3" {
		t.Errorf("分页/is_web 参数不符: %s", raw)
	}
	if q.Get("start_time") == "" || q.Get("end_time") == "" {
		t.Errorf("缺少起止时间参数: %s", raw)
	}
}

func TestResponseParsesMessageAndFlexibleFields(t *testing.T) {
	body := `{"code":40204,"message":"权益积分余额不足","data":{"total":1,"arr":[{"domain":"example.com","port":"443","status_code":"200"}]}}`
	var resp model.HunterResponse
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatalf("解析 Hunter 响应失败: %v", err)
	}
	if resp.Code != 40204 || resp.Message != "权益积分余额不足" {
		t.Fatalf("错误信息解析不符: %+v", resp)
	}
	if len(resp.Data.Arr) != 1 || resp.Data.Arr[0].Port != "443" || resp.Data.Arr[0].StatusCode != "200" {
		t.Fatalf("兼容字段解析不符: %+v", resp.Data.Arr)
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
			_, _ = w.Write([]byte(`{"code":200,"data":{"total":0,"arr":[]}}`))
		}))
		defer ts.Close()

		got := captureStdout(t, func() {
			svc := New(&model.HunterConfig{URL: ts.URL, Key: "secret-key", Size: 10}, output.New())
			if err := svc.Search(context.Background(), "example.com", filepath.Join(t.TempDir(), "hunter.xlsx")); err != nil {
				t.Errorf("Search 失败: %v", err)
			}
		})
		if strings.Contains(got, "域名") || strings.Contains(got, "+---") {
			t.Fatalf("无结果时应不输出表头: %q", got)
		}
	})

	t.Run("有结果才输出表头且首页只请求一次", func(t *testing.T) {
		ip := fmt.Sprintf("192.0.2.%d", 11)
		var calls int
		ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls++
			if r.URL.Query().Get("page_size") != "100" {
				t.Errorf("探针应按 pageSizeLarge 请求首页，实际 page_size=%s", r.URL.Query().Get("page_size"))
			}
			_, _ = fmt.Fprintf(w, `{"code":200,"data":{"total":1,"arr":[{"domain":"example.com","url":"https://example.com","web_title":"Title","ip":%q,"port":443,"status_code":200}]}}`, ip)
		}))
		defer ts.Close()

		filename := filepath.Join(t.TempDir(), "hunter.xlsx")
		out := output.New()
		defer out.CloseJSONFile(filename)
		svc := New(&model.HunterConfig{URL: ts.URL, Key: "secret-key", Size: 10}, out)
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
