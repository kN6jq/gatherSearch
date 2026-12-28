// Package zone 实现 0.zone 平台企业资产与域名信息查询。
package zone

import (
	"context"
	"fmt"
	"net/url"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/utility/httpclient"
)

// Service 0.zone 搜索服务。
type Service struct {
	cfg *model.ZoneConfig
	out *output.Service
}

// New 创建 0.zone 搜索服务。
func New(cfg *model.ZoneConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// SearchSite 按企业名称查询资产信息。
func (s *Service) SearchSite(ctx context.Context, name string, filename string) error {
	reqURL := fmt.Sprintf("%ssite?key=%s&name=%s&pagesize=%d", s.cfg.URL, s.cfg.Key, url.QueryEscape(name), s.cfg.Size)
	g.Log().Infof(ctx, "正在请求Zone Site API: %s", reqURL)

	var results model.ZoneSiteResponse
	resp, err := httpclient.Get(ctx, reqURL, &results)
	if err != nil {
		return gerror.Wrap(err, "Zone Site 请求失败")
	}
	if resp.StatusCode != 200 {
		return gerror.Newf("Zone Site API 请求失败: HTTP %d", resp.StatusCode)
	}

	total := gconv.Int(results.Total)
	g.Log().Infof(ctx, "共搜索到数据: %d 个", total)
	if total <= 0 {
		return nil
	}

	s.out.PrintTableHeader()

	var rows [][]string
	for _, item := range results.Data {
		area, country, _ := iploc.Query(ctx, item.Ip)
		domain := extractDomain(item.Url)

		s.out.PrintTableRow(domain, item.Url, item.Title, item.Ip, item.Port, item.Status_code, country, area)
		rows = append(rows, []string{domain, item.Url, item.Title, item.Ip, item.Port, item.Status_code, country, area})
	}
	if len(rows) > 0 {
		if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
			g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
		}
	}

	s.out.PrintTableFooter()
	return nil
}

// SearchDomain 按域名查询关联资产信息。
func (s *Service) SearchDomain(ctx context.Context, domain string, filename string) error {
	reqURL := fmt.Sprintf("%sdomain?key=%s&domain=%s&pagesize=%d", s.cfg.URL, s.cfg.Key, url.QueryEscape(domain), s.cfg.Size)
	g.Log().Infof(ctx, "正在请求Zone Domain API: %s", reqURL)

	var results model.ZoneDomainResponse
	resp, err := httpclient.Get(ctx, reqURL, &results)
	if err != nil {
		return gerror.Wrap(err, "Zone Domain 请求失败")
	}
	if resp.StatusCode != 200 {
		return gerror.Newf("Zone Domain API 请求失败: HTTP %d", resp.StatusCode)
	}

	total := gconv.Int(results.Total)
	g.Log().Infof(ctx, "共搜索到数据: %d 个", total)
	if total <= 0 {
		return nil
	}

	s.out.PrintTableHeader()

	var rows [][]string
	for _, item := range results.Data {
		area, country, _ := iploc.Query(ctx, item.Msg.Ip)

		s.out.PrintTableRow(item.Domain, item.Url, "", item.Msg.Ip, "", "", country, area)
		rows = append(rows, []string{item.Domain, item.Url, "", item.Msg.Ip, "", "", country, area})
	}
	if len(rows) > 0 {
		if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
			g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
		}
	}

	s.out.PrintTableFooter()
	return nil
}

func extractDomain(rawURL string) string {
	if rawURL == "" {
		return ""
	}
	start := 0
	if gstr.HasPrefix(rawURL, "http://") {
		start = 7
	} else if gstr.HasPrefix(rawURL, "https://") {
		start = 8
	}
	end := start
	for i := start; i < len(rawURL); i++ {
		if rawURL[i] == '/' || rawURL[i] == ':' {
			break
		}
		end = i + 1
	}
	if end > start {
		return rawURL[start:end]
	}
	return rawURL
}
