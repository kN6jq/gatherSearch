package hunter

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"testing"

	"github.com/kN6jq/gatherSearch/internal/model"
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
