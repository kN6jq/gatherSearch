package fofa

import (
	"context"
	"encoding/base64"
	"net/url"
	"strings"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/model"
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
