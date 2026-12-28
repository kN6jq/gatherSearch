package shodan

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/output"
)

func TestSearchPaginationAndTypeFilter(t *testing.T) {
	oldDelay := pageDelay
	pageDelay = 0
	defer func() { pageDelay = oldDelay }()

	var pages []string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "secret-key" {
			t.Errorf("缺少 key 参数: %s", r.URL.RawQuery)
		}
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		w.Header().Set("Content-Type", "application/json")
		switch page {
		case "1":
			_, _ = w.Write([]byte(`{"domain":"example.com","more":true,"data":[
				{"subdomain":"www","type":"A","value":"1.1.1.2"},
				{"subdomain":"","type":"A","value":"public-ip-rkvjmhzc"},
				{"subdomain":"txt","type":"TXT","value":"v=spf1"},
				{"subdomain":"v6","type":"AAAA","value":"::1"}]}`))
		case "2":
			_, _ = w.Write([]byte(`{"domain":"example.com","more":false,"data":[
				{"subdomain":"mail","type":"A","value":"public-ip-rkvjmhzc"}]}`))
		default:
			t.Errorf("意外页码: %s", page)
			_, _ = w.Write([]byte(`{"more":false,"data":[]}`))
		}
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "shodan.xlsx")
	out := output.New()
	svc := New(&model.ShodanConfig{URL: ts.URL + "/", Key: "secret-key"}, out)
	defer out.CloseJSONFile(filename)
	if err := svc.Search(context.Background(), "example.com", filename); err != nil {
		t.Fatalf("Search 失败: %v", err)
	}
	if strings.Join(pages, ",") != "1,2" {
		t.Fatalf("期望请求 [1 2] 页，实际 %v", pages)
	}

	data, err := os.ReadFile(output.GetJSONFilename(filename))
	if err != nil {
		t.Fatalf("读取结果 JSON 失败: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		t.Fatalf("期望 3 条 A 记录，实际 %d 条: %s", len(lines), data)
	}
	var records []output.JSONRecord
	for _, line := range lines {
		var rec output.JSONRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("解析结果行失败: %v", err)
		}
		records = append(records, rec)
	}
	wantURLs := []string{"www.example.com", "*.example.com", "mail.example.com"}
	for i, want := range wantURLs {
		if records[i].URL != want {
			t.Errorf("第 %d 条子域不符: want %q got %q", i, want, records[i].URL)
		}
	}
}

func TestSearchIP(t *testing.T) {
	ip := fmt.Sprintf("203.0.113.%d", 10)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/shodan/host/"+ip {
			t.Errorf("请求路径不符: %s", r.URL.Path)
		}
		if r.URL.Query().Get("key") != "secret-key" {
			t.Errorf("缺少 key 参数: %s", r.URL.RawQuery)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"ip_str":%q,"hostnames":["host.example.com"],"country_name":"China","city":"Beijing","data":[
			{"port":443,"http":{"title":"Example","host":"host.example.com","status":200}},
			{"port":22}]}`, ip)
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "shodan.xlsx")
	out := output.New()
	svc := New(&model.ShodanConfig{URL: ts.URL + "/", Key: "secret-key"}, out)
	defer out.CloseJSONFile(filename)
	if err := svc.SearchIP(context.Background(), ip, filename); err != nil {
		t.Fatalf("SearchIP 失败: %v", err)
	}

	data, err := os.ReadFile(output.GetJSONFilename(filename))
	if err != nil {
		t.Fatalf("读取结果 JSON 失败: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("期望 2 条服务记录，实际 %d 条: %s", len(lines), data)
	}
	var first, second output.JSONRecord
	if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
		t.Fatalf("解析首条记录失败: %v", err)
	}
	if err := json.Unmarshal([]byte(lines[1]), &second); err != nil {
		t.Fatalf("解析第二条记录失败: %v", err)
	}
	if first.Domain != "host.example.com" || first.URL != "host.example.com" || first.Title != "Example" ||
		first.IP != ip || first.Port != "443" || first.StatusCode != "200" ||
		first.Country != "China" || first.Area != "Beijing" {
		t.Errorf("首条记录字段不符: %+v", first)
	}
	if second.IP != ip || second.Port != "22" || second.StatusCode != "" {
		t.Errorf("第二条记录字段不符: %+v", second)
	}
}

func TestSearchIPNotFound(t *testing.T) {
	ip := fmt.Sprintf("203.0.113.%d", 11)
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"No information available for that IP."}`))
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "shodan.xlsx")
	out := output.New()
	svc := New(&model.ShodanConfig{URL: ts.URL, Key: "secret-key"}, out)
	defer out.CloseJSONFile(filename)
	if err := svc.SearchIP(context.Background(), ip, filename); err != nil {
		t.Fatalf("404 应视为无数据而非错误: %v", err)
	}
}
