package shodandb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/service/output"
)

func TestSearchNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"detail":"No information available"}`))
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "db.xlsx")
	out := output.New()
	defer out.CloseJSONFile(filename)
	svc := &Service{out: out, baseURL: ts.URL}
	if err := svc.Search(context.Background(), "1.1.1.2", filename); err != nil {
		t.Fatalf("404 应视为无数据而非错误: %v", err)
	}
	if _, err := os.Stat(output.GetJSONFilename(filename)); !os.IsNotExist(err) {
		t.Fatalf("无数据时不应生成 JSON 文件")
	}
}

func TestSearchPortsAndHostname(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"1.1.1.2","ports":[80,443],"hostnames":["a.example.com","b.example.com"]}`))
	}))
	defer ts.Close()

	filename := filepath.Join(t.TempDir(), "db.xlsx")
	out := output.New()
	defer out.CloseJSONFile(filename)
	svc := &Service{out: out, baseURL: ts.URL}
	if err := svc.Search(context.Background(), "1.1.1.2", filename); err != nil {
		t.Fatalf("Search 失败: %v", err)
	}
	data, err := os.ReadFile(output.GetJSONFilename(filename))
	if err != nil {
		t.Fatalf("读取结果 JSON 失败: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("期望每个端口一行共 2 行，实际 %d 行", len(lines))
	}
	var recs []output.JSONRecord
	for _, line := range lines {
		var rec output.JSONRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, rec)
	}
	if recs[0].Domain != "a.example.com" || recs[1].Domain != "a.example.com" {
		t.Errorf("域名应取第一个 hostname: %+v", recs)
	}
	if recs[0].Port != "80" || recs[1].Port != "443" {
		t.Errorf("端口不符: %+v", recs)
	}
}
