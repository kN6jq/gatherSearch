// Package zone 实现 0.zone 平台企业资产与域名信息查询。
package zone

import (
	"context"
	"net/url"
	"strings"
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

const (
	maxZonePages    = 100 // 翻页上限，防止异常 total/响应导致无限请求
	maxZonePageSize = 100 // 0.zone 接口单页上限
)

// pageDelay 翻页间隔，避免触发 0.zone 频率限制；测试中可置 0。
var pageDelay = time.Second

// Service 0.zone 搜索服务。
type Service struct {
	cfg *model.ZoneConfig
	out *output.Service
}

// New 创建 0.zone 搜索服务。
func New(cfg *model.ZoneConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// pageSize 校验并返回单页数量配置；超过接口上限时按上限请求。
func (s *Service) pageSize(ctx context.Context) (int, error) {
	if s.cfg.Size <= 0 {
		return 0, gerror.Newf("zone.size 配置无效: %d（必须大于 0）", s.cfg.Size)
	}
	if s.cfg.Size > maxZonePageSize {
		g.Log().Warningf(ctx, "zone.size=%d 超过 0.zone 单页上限 %d，已按 %d 请求", s.cfg.Size, maxZonePageSize, maxZonePageSize)
		return maxZonePageSize, nil
	}
	return s.cfg.Size, nil
}

// SearchSite 按企业名称查询资产信息，按 total 自动翻页。
func (s *Service) SearchSite(ctx context.Context, name string, filename string) error {
	pagesize, err := s.pageSize(ctx)
	if err != nil {
		return err
	}
	endpoint := s.endpoint()
	g.Log().Infof(ctx, "正在请求Zone Site API: %s", endpoint)

	headerPrinted := false
	defer func() {
		if headerPrinted {
			s.out.PrintTableFooter()
		}
	}()

	total := -1
	collected := 0
	for page := 1; page <= maxZonePages; page++ {
		if page > 1 && pageDelay > 0 {
			time.Sleep(pageDelay)
		}

		payload := model.ZoneRequest{
			Query:     name,
			QueryType: "site",
			Page:      page,
			Pagesize:  pagesize,
			ZoneKeyID: s.cfg.Key,
		}
		var results model.ZoneSiteResponse
		resp, err := httpclient.PostJSON(ctx, endpoint, payload, &results)
		if err != nil {
			return gerror.Wrapf(err, "Zone Site 请求失败（第 %d 页）", page)
		}
		if resp.StatusCode != 200 {
			return gerror.Newf("Zone Site API 请求失败: HTTP %d（第 %d 页）", resp.StatusCode, page)
		}
		if err := checkZoneCode("Site", results.Code, results.Message); err != nil {
			return err
		}

		if page == 1 {
			total = gconv.Int(results.Total)
			g.Log().Infof(ctx, "共搜索到数据: %d 个", total)
			if total <= 0 {
				return nil
			}
		}

		if len(results.Data) == 0 {
			break
		}

		var rows [][]string
		for _, item := range results.Data {
			area, country, _ := iploc.Query(ctx, item.Ip)
			domain := extractDomain(item.Url)
			port := gconv.String(item.Port)
			statusCode := gconv.String(item.Status_code)
			if !headerPrinted {
				s.out.PrintTableHeader()
				headerPrinted = true
			}
			s.out.PrintTableRow(domain, item.Url, item.Title, item.Ip, port, statusCode, country, area)
			rows = append(rows, []string{domain, item.Url, item.Title, item.Ip, port, statusCode, country, area})
		}
		if len(rows) > 0 {
			if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
				g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
			}
		}
		collected += len(rows)

		if collected >= total {
			break
		}
		if page == maxZonePages {
			g.Log().Warningf(ctx, "Zone Site 结果超过 %d 页，已截断", maxZonePages)
		}
	}
	return nil
}

// SearchDomain 按域名查询关联资产信息，按 total 自动翻页。
func (s *Service) SearchDomain(ctx context.Context, domain string, filename string) error {
	pagesize, err := s.pageSize(ctx)
	if err != nil {
		return err
	}
	endpoint := s.endpoint()
	g.Log().Infof(ctx, "正在请求Zone Domain API: %s", endpoint)

	headerPrinted := false
	defer func() {
		if headerPrinted {
			s.out.PrintTableFooter()
		}
	}()

	total := -1
	collected := 0
	for page := 1; page <= maxZonePages; page++ {
		if page > 1 && pageDelay > 0 {
			time.Sleep(pageDelay)
		}

		payload := model.ZoneRequest{
			Query:     domain,
			QueryType: "domain",
			Page:      page,
			Pagesize:  pagesize,
			ZoneKeyID: s.cfg.Key,
		}
		var results model.ZoneDomainResponse
		resp, err := httpclient.PostJSON(ctx, endpoint, payload, &results)
		if err != nil {
			return gerror.Wrapf(err, "Zone Domain 请求失败（第 %d 页）", page)
		}
		if resp.StatusCode != 200 {
			return gerror.Newf("Zone Domain API 请求失败: HTTP %d（第 %d 页）", resp.StatusCode, page)
		}
		if err := checkZoneCode("Domain", results.Code, results.Message); err != nil {
			return err
		}

		if page == 1 {
			total = gconv.Int(results.Total)
			g.Log().Infof(ctx, "共搜索到数据: %d 个", total)
			if total <= 0 {
				return nil
			}
		}

		if len(results.Data) == 0 {
			break
		}

		var rows [][]string
		for _, item := range results.Data {
			area, country, _ := iploc.Query(ctx, item.Msg.Ip)
			if !headerPrinted {
				s.out.PrintTableHeader()
				headerPrinted = true
			}
			s.out.PrintTableRow(item.Domain, item.Url, "", item.Msg.Ip, "", "", country, area)
			rows = append(rows, []string{item.Domain, item.Url, "", item.Msg.Ip, "", "", country, area})
		}
		if len(rows) > 0 {
			if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
				g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
			}
		}
		collected += len(rows)

		if collected >= total {
			break
		}
		if page == maxZonePages {
			g.Log().Warningf(ctx, "Zone Domain 结果超过 %d 页，已截断", maxZonePages)
		}
	}
	return nil
}

// endpoint 返回 0.zone 数据接口地址，兼容配置中末尾带或不带 "/"。
func (s *Service) endpoint() string {
	return gstr.TrimRight(s.cfg.URL, "/") + "/"
}

// checkZoneCode 校验 0.zone 业务返回码，0 或 200 视为成功。
func checkZoneCode(apiName string, code int, message string) error {
	if code == 200 || code == 0 {
		return nil
	}
	return gerror.Newf("Zone %s API 返回错误: code=%d, message=%s", apiName, code, message)
}

// extractDomain 从 URL 中提取主机名，兼容带/不带协议的写法。
func extractDomain(rawURL string) string {
	rawURL = gstr.Trim(rawURL)
	if rawURL == "" {
		return ""
	}
	candidate := rawURL
	if !strings.Contains(candidate, "://") {
		candidate = "//" + candidate
	}
	u, err := url.Parse(candidate)
	if err != nil || u.Hostname() == "" {
		return rawURL
	}
	return u.Hostname()
}
