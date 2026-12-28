// Package shodan 实现 Shodan 域名 DNS 信息查询。
package shodan

import (
	"context"
	"net/url"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/utility/httpclient"
)

// Service Shodan 搜索服务。
type Service struct {
	cfg *model.ShodanConfig
	out *output.Service
}

// New 创建 Shodan 搜索服务。
func New(cfg *model.ShodanConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// Search 查询域名关联的 DNS 记录并写入结果。
func (s *Service) Search(ctx context.Context, domain string, filename string) error {
	reqURL := gstr.TrimRight(s.cfg.URL, "/") + "/dns/domain/" + url.PathEscape(domain) + "?key=" + s.cfg.Key
	g.Log().Infof(ctx, "正在请求Shodan API: %s", reqURL)

	var results model.ShodanDNSResponse
	resp, err := httpclient.Get(ctx, reqURL, &results)
	if err != nil {
		return gerror.Wrap(err, "Shodan 请求失败")
	}
	if resp.StatusCode != 200 {
		return gerror.Newf("Shodan API 请求失败: HTTP %d", resp.StatusCode)
	}

	if len(results.Data) == 0 {
		g.Log().Infof(ctx, "未找到域名 %s 的相关数据", domain)
		return nil
	}

	s.out.PrintTableHeader()

	var rows [][]string
	for _, item := range results.Data {
		if item.Value == "" {
			continue
		}

		subdomain := item.Subdomain
		if subdomain == "" {
			subdomain = "*." + domain
		} else {
			subdomain = subdomain + "." + domain
		}

		area, country, _ := iploc.Query(ctx, item.Value)
		s.out.PrintTableRow(domain, subdomain, "", item.Value, "", "", country, area)
		rows = append(rows, []string{domain, subdomain, "", item.Value, "", "", country, area})
	}

	if len(rows) > 0 {
		if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
			g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
		}
	}

	s.out.PrintTableFooter()
	return nil
}
