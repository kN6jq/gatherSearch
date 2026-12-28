// Package shodan 实现 Shodan 域名 DNS 信息查询。
package shodan

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/utility/httpclient"
)

const maxDNSPages = 100 // 翻页上限，防止异常响应（more 恒为 true）导致无限请求

// pageDelay 翻页间隔，遵守 Shodan 频率限制；测试中可置 0。
var pageDelay = time.Second

// Service Shodan 搜索服务。
type Service struct {
	cfg *model.ShodanConfig
	out *output.Service
}

// New 创建 Shodan 搜索服务。
func New(cfg *model.ShodanConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// Search 查询域名关联的全部 DNS 记录（仅输出 A 记录），自动翻页并写入结果。
func (s *Service) Search(ctx context.Context, domain string, filename string) error {
	endpoint := gstr.TrimRight(s.cfg.URL, "/") + "/dns/domain/" + url.PathEscape(domain)
	g.Log().Infof(ctx, "正在请求Shodan API: %s", endpoint)

	headerPrinted := false
	defer func() {
		if headerPrinted {
			s.out.PrintTableFooter()
		}
	}()

	rowCount := 0
	for page := 1; page <= maxDNSPages; page++ {
		if page > 1 && pageDelay > 0 {
			time.Sleep(pageDelay)
		}

		params := url.Values{}
		params.Set("key", s.cfg.Key)
		params.Set("page", gconv.String(page))
		reqURL := endpoint + "?" + params.Encode()

		var results model.ShodanDNSResponse
		resp, err := httpclient.Get(ctx, reqURL, &results)
		if err != nil {
			return gerror.Wrapf(err, "Shodan 请求失败（第 %d 页）", page)
		}
		if resp.StatusCode != 200 {
			return gerror.Newf("Shodan API 请求失败: HTTP %d（第 %d 页）", resp.StatusCode, page)
		}

		var rows [][]string
		for _, item := range results.Data {
			if item.Type != "A" || item.Value == "" {
				continue
			}

			subdomain := item.Subdomain
			if subdomain == "" {
				subdomain = "*." + domain
			} else {
				subdomain = subdomain + "." + domain
			}

			area, country, _ := iploc.Query(ctx, item.Value)
			if !headerPrinted {
				s.out.PrintTableHeader()
				headerPrinted = true
			}
			s.out.PrintTableRow(domain, subdomain, "", item.Value, "", "", country, area)
			rows = append(rows, []string{domain, subdomain, "", item.Value, "", "", country, area})
		}

		if len(rows) > 0 {
			if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
				g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
			}
			rowCount += len(rows)
		}

		if !results.More {
			break
		}
		if page == maxDNSPages {
			g.Log().Warningf(ctx, "Shodan DNS 结果超过 %d 页，已截断", maxDNSPages)
		}
	}

	if rowCount == 0 {
		g.Log().Infof(ctx, "未找到域名 %s 的 A 记录", domain)
	}
	return nil
}

// SearchIP 查询单个 IP 的主机详情（开放端口、HTTP 标题/状态码等）并写入结果。
func (s *Service) SearchIP(ctx context.Context, ip string, filename string) error {
	endpoint := gstr.TrimRight(s.cfg.URL, "/") + "/shodan/host/" + url.PathEscape(ip)
	g.Log().Infof(ctx, "正在请求Shodan API: %s", endpoint)

	params := url.Values{}
	params.Set("key", s.cfg.Key)
	reqURL := endpoint + "?" + params.Encode()

	var results model.ShodanHostResponse
	resp, err := httpclient.Get(ctx, reqURL, &results)
	if err != nil {
		return gerror.Wrapf(err, "Shodan 请求失败（%s）", ip)
	}
	if resp.StatusCode == http.StatusNotFound {
		g.Log().Infof(ctx, "未找到IP %s 的相关数据", ip)
		return nil
	}
	if resp.StatusCode != http.StatusOK {
		return gerror.Newf("Shodan API 请求失败: HTTP %d（%s）", resp.StatusCode, ip)
	}

	resultIP := results.IP
	if resultIP == "" {
		resultIP = ip
	}
	country, area := results.CountryName, results.City
	if country == "" && area == "" {
		area, country, _ = iploc.Query(ctx, resultIP)
	}

	var banners []model.ShodanHostBanner
	if len(results.Data) > 0 {
		banners = results.Data
	} else {
		// 部分账号/响应仅返回 ports 数组，没有逐端口 Banner 时按端口补行。
		for _, port := range results.Ports {
			banners = append(banners, model.ShodanHostBanner{Port: port})
		}
	}
	if len(banners) == 0 {
		g.Log().Infof(ctx, "IP %s 没有开放端口信息", resultIP)
		return nil
	}

	domain := firstNonEmpty(results.Hostnames, results.Domains, banners[0].Hostnames, banners[0].Domains)

	headerPrinted := false
	var rows [][]string
	for _, banner := range banners {
		if banner.Port <= 0 {
			continue
		}
		title, host, statusCode := banner.Title, "", ""
		if banner.HTTP != nil {
			if banner.HTTP.Title != "" {
				title = banner.HTTP.Title
			}
			host = banner.HTTP.Host
			statusCode = gconv.String(banner.HTTP.Status)
		}
		portStr := gconv.String(banner.Port)
		if !headerPrinted {
			s.out.PrintTableHeader()
			headerPrinted = true
		}
		s.out.PrintTableRow(domain, host, title, resultIP, portStr, statusCode, country, area)
		rows = append(rows, []string{domain, host, title, resultIP, portStr, statusCode, country, area})
	}
	if len(rows) == 0 {
		g.Log().Infof(ctx, "IP %s 没有有效端口信息", resultIP)
		return nil
	}
	if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
		g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
	}
	s.out.PrintTableFooter()
	return nil
}

// firstNonEmpty 返回首个非空列表的首个非空字符串。
func firstNonEmpty(lists ...[]string) string {
	for _, list := range lists {
		for _, item := range list {
			if item != "" {
				return item
			}
		}
	}
	return ""
}
