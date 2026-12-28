package zone

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/output"
)

func TestEndpoint(t *testing.T) {
	cases := []struct{ base, want string }{
		{"https://0.zone/api/data/", "https://0.zone/api/data/"},
		{"https://0.zone/api/data", "https://0.zone/api/data/"},
	}
	for _, c := range cases {
		s := New(&model.ZoneConfig{URL: c.base}, nil)
		if got := s.endpoint(); got != c.want {
			t.Errorf("endpoint(%q)=%q, want %q", c.base, got, c.want)
		}
	}
}

func TestCheckZoneCode(t *testing.T) {
	if err := checkZoneCode("Site", 200, "success"); err != nil {
		t.Errorf("code=200 应通过: %v", err)
	}
	if err := checkZoneCode("Site", 0, ""); err != nil {
		t.Errorf("code=0 应通过: %v", err)
	}
	if err := checkZoneCode("Site", 401, "invalid key"); err == nil {
		t.Errorf("code=401 应返回错误")
	}
}

func TestExtractDomain(t *testing.T) {
	cases := map[string]string{
		"https://Example.com:8443/a": "Example.com",
		"HTTP://example.com/path":    "example.com",
		"example.com:8080/path":      "example.com",
		"sub.example.com":            "sub.example.com",
		"":                           "",
	}
	for raw, want := range cases {
		if got := extractDomain(raw); got != want {
			t.Errorf("extractDomain(%q)=%q, want %q", raw, got, want)
		}
	}
}

func TestSearchSitePagination(t *testing.T) {
	oldDelay := pageDelay
	pageDelay = 0
	defer func() { pageDelay = oldDelay }()

	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("应使用 POST 请求，实际 %s", r.Method)
		}
		if r.URL.Path != "/api/data/" {
			t.Errorf("请求路径不符: %s", r.URL.Path)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("Content-Type 应为 JSON，实际 %s", ct)
		}
		var req model.ZoneRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("解析请求体失败: %v", err)
		}
		if req.Query != "某某科技" || req.QueryType != "site" || req.ZoneKeyID != "secret-key" {
			t.Errorf("请求体不符: %+v", req)
		}
		if req.Pagesize != maxZonePageSize {
			t.Errorf("zone.size 超限时应按 %d 请求，实际 %d", maxZonePageSize, req.Pagesize)
		}
		page := strconv.Itoa(req.Page)
		pages = append(pages, page)
		w.Header().Set("Content-Type", "application/json")
		if page == "1" {
			_, _ = w.Write([]byte(`{"code":0,"message":"success","sort":{"timestamp":{"order":"desc"}},"page":null,"pagesize":100,"total":2,"data":[{"url":"https://Example.com:8443/a","title":"首页","status_code":200,"ip":"1.1.1.1","port":443}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"code":0,"message":"success","sort":{"timestamp":{"order":"desc"}},"page":2,"pagesize":100,"total":"2","data":[{"url":"sub.example.com/path","title":"子域","status_code":"200","ip":"1.1.1.2","port":"80"}]}`))
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "zone_site.xlsx")
	out := output.New()
	defer out.CloseJSONFile(filename)
	svc := New(&model.ZoneConfig{URL: ts.URL + "/api/data/", Key: "secret-key", Size: 10000}, out)
	if err := svc.SearchSite(context.Background(), "某某科技", filename); err != nil {
		t.Fatalf("SearchSite 失败: %v", err)
	}
	if strings.Join(pages, ",") != "1,2" {
		t.Fatalf("期望请求 [1 2] 页，实际 %v", pages)
	}

	data, err := os.ReadFile(output.GetJSONFilename(filename))
	if err != nil {
		t.Fatalf("读取结果 JSON 失败: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("期望 2 行结果，实际 %d 行", len(lines))
	}
	if !strings.Contains(lines[0], `"domain":"Example.com"`) || !strings.Contains(lines[1], `"domain":"sub.example.com"`) {
		t.Fatalf("结果域名提取不符: %s", data)
	}
}

func TestSearchDomainCodeError(t *testing.T) {
	oldDelay := pageDelay
	pageDelay = 0
	defer func() { pageDelay = oldDelay }()

	var calls int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPost {
			t.Errorf("应使用 POST 请求，实际 %s", r.Method)
		}
		var req model.ZoneRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("解析请求体失败: %v", err)
		}
		if req.Query != "example.com" || req.QueryType != "domain" {
			t.Errorf("domain 请求体不符: %+v", req)
		}
		_, _ = w.Write([]byte(`{"code":401,"message":"invalid key","total":"0","data":[]}`))
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "zone_domain.xlsx")
	out := output.New()
	defer out.CloseJSONFile(filename)
	svc := New(&model.ZoneConfig{URL: ts.URL + "/api/data/", Key: "bad", Size: 10}, out)
	err := svc.SearchDomain(context.Background(), "example.com", filename)
	if err == nil || !strings.Contains(err.Error(), "code=401") {
		t.Fatalf("业务码 401 应返回错误，实际 %v", err)
	}
	if calls != 1 {
		t.Fatalf("业务错误后不应继续翻页，实际请求 %d 次", calls)
	}
}
