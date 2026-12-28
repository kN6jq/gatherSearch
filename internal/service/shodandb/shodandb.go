// Package shodandb 实现基于 Shodan InternetDB 的开放端口查询（无需 API Key）。
package shodandb

import (
	"context"
	"net/http"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/utility/httpclient"
)

const apiBaseURL = "https://internetdb.shodan.io/"

// Service Shodan InternetDB 查询服务。
type Service struct {
	out     *output.Service
	baseURL string
}

// New 创建 Shodan InternetDB 查询服务。
func New(out *output.Service) *Service {
	return &Service{out: out, baseURL: apiBaseURL}
}

func (s *Service) buildURL(ip string) string {
	base := s.baseURL
	if base == "" {
		base = apiBaseURL
	}
	return gstr.TrimRight(base, "/") + "/" + ip
}

// Search 查询单个 IP 的开放端口与主机名并写入结果。
func (s *Service) Search(ctx context.Context, ip string, filename string) error {
	reqURL := s.buildURL(ip)
	g.Log().Infof(ctx, "正在请求ShodanDB API: %s", reqURL)

	var results struct {
		Hostnames []interface{} `json:"hostnames"`
		IP        string        `json:"ip"`
		Ports     []int         `json:"ports"`
	}
	resp, err := httpclient.Get(ctx, reqURL, &results)
	if err != nil {
		return gerror.Wrap(err, "ShodanDB 请求失败")
	}
	if resp.StatusCode == http.StatusNotFound {
		g.Log().Infof(ctx, "未找到IP %s 的相关数据", ip)
		return nil
	}
	if resp.StatusCode != 200 {
		return gerror.Newf("ShodanDB API 请求失败: HTTP %d", resp.StatusCode)
	}

	if results.IP == "" {
		g.Log().Infof(ctx, "未找到IP %s 的相关数据", ip)
		return nil
	}
	if len(results.Ports) == 0 {
		g.Log().Infof(ctx, "IP %s 没有开放端口信息", ip)
		return nil
	}

	s.out.PrintTableHeader()

	area, country, _ := iploc.Query(ctx, results.IP)
	domain := firstHostname(results.Hostnames)

	var rows [][]string
	for _, port := range results.Ports {
		portStr := gconv.String(port)
		s.out.PrintTableRow(domain, "", "", results.IP, portStr, "", country, area)
		rows = append(rows, []string{domain, "", "", results.IP, portStr, "", country, area})
	}

	if len(rows) > 0 {
		if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
			g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
		}
	}

	s.out.PrintTableFooter()
	return nil
}

func firstHostname(hostnames []interface{}) string {
	for _, h := range hostnames {
		if str, ok := h.(string); ok && str != "" {
			return str
		}
	}
	return ""
}
