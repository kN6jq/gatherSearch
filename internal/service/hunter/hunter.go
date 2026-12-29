// Package hunter 实现奇安信 Hunter 平台资产搜索。
package hunter

import (
	"context"
	"encoding/base64" // Hunter 要求 URL-safe 无填充 Base64，GoFrame gbase64 暂无对应变体，保留标准库
	"net/url"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/kN6jq/gatherSearch/internal/model"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/utility/httpclient"
)

const (
	pageSizeLarge  = 100
	maxRetries     = 5 // 单页最大重试次数，避免无限重试卡死
	rateLimitDelay = 10 * time.Second
)

// requestDelay 每页查询间隔，测试中可置 0。
var requestDelay = 3 * time.Second

// Service Hunter 搜索服务。
type Service struct {
	cfg *model.HunterConfig
	out *output.Service
}

// New 创建 Hunter 搜索服务。
func New(cfg *model.HunterConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// Search 按查询语法检索并分页拉取结果，实时写入 filename 对应的 JSONL。
func (s *Service) Search(ctx context.Context, query string, filename string) error {
	searchData := base64.RawURLEncoding.EncodeToString([]byte(query))

	// 探针直接按 pageSizeLarge 拉取第 1 页：同时拿到总数与首页数据，避免重复请求首页。
	var testResults model.HunterResponse
	resp, err := httpclient.Get(ctx, s.buildRequestURL(searchData, 1, pageSizeLarge), &testResults)
	if err != nil {
		return gerror.Wrap(err, "Hunter API 请求失败")
	}
	if resp.StatusCode != 200 {
		return gerror.Newf("Hunter API 请求失败，状态码: %d", resp.StatusCode)
	}
	if testResults.Code != 200 {
		return gerror.Newf("Hunter API 返回业务错误, code=%d, message=%s", testResults.Code, testResults.Message)
	}

	total := testResults.Data.Total
	g.Log().Infof(ctx, "Hunter API 返回总数: %d", total)
	if total == 0 {
		g.Log().Warning(ctx, "Hunter API 返回数据为空，请检查 API 配置或网络")
		return nil
	}

	maxResults := total
	if !s.cfg.All && s.cfg.Size < maxResults {
		maxResults = s.cfg.Size
		g.Log().Infof(ctx, "根据配置限制，将只获取 %d 条数据", maxResults)
	}

	size := pageSizeLarge

	processedCount := 0
	pageIndex := 1
	retryCount := 0
	var loopErr error
	headerPrinted := false
	firstPage := &testResults

pageLoop:
	for processedCount < maxResults {
		var results model.HunterResponse
		if pageIndex == 1 && firstPage != nil {
			results = *firstPage
			firstPage = nil
		} else {
			time.Sleep(requestDelay)
			g.Log().Infof(ctx, "正在请求Hunter API第 %d 页数据", pageIndex)

			response, reqErr := httpclient.Get(ctx, s.buildRequestURL(searchData, pageIndex, size), &results)
			if reqErr != nil {
				retryCount++
				if retryCount >= maxRetries {
					g.Log().Warningf(ctx, "Hunter API 请求连续失败 %d 次，终止该查询: %v", retryCount, reqErr)
					loopErr = gerror.Wrapf(reqErr, "Hunter API 请求连续失败 %d 次", retryCount)
					break pageLoop
				}
				g.Log().Warningf(ctx, "Hunter API 请求失败 (重试 %d/%d): %v", retryCount, maxRetries, reqErr)
				continue
			}
			if response.StatusCode != 200 {
				retryCount++
				if retryCount >= maxRetries {
					g.Log().Warningf(ctx, "Hunter API 请求失败，状态码: %d，重试 %d 次仍失败，终止该查询", response.StatusCode, retryCount)
					loopErr = gerror.Newf("Hunter API 请求失败，状态码: %d", response.StatusCode)
					break pageLoop
				}
				g.Log().Warningf(ctx, "Hunter API 请求失败，状态码: %d (重试 %d/%d)", response.StatusCode, retryCount, maxRetries)
				continue
			}
			if results.Code != 200 {
				if results.Code == 429 || results.Code == 401 || results.Code == 403 {
					retryCount++
					if retryCount >= maxRetries {
						g.Log().Warningf(ctx, "Hunter API 返回业务错误, code=%d, message=%s，重试 %d 次仍失败，终止该查询", results.Code, results.Message, retryCount)
						loopErr = gerror.Newf("Hunter API 返回业务错误, code=%d, message=%s", results.Code, results.Message)
						break pageLoop
					}
					g.Log().Warningf(ctx, "Hunter API 返回业务错误, code=%d, message=%s，可能触发限流或权限不足，等待10秒后重试 (%d/%d)...", results.Code, results.Message, retryCount, maxRetries)
					time.Sleep(rateLimitDelay)
					continue
				}
				g.Log().Warningf(ctx, "Hunter API 返回业务错误, code=%d, message=%s", results.Code, results.Message)
				loopErr = gerror.Newf("Hunter API 返回业务错误, code=%d, message=%s", results.Code, results.Message)
				break pageLoop
			}
		}
		retryCount = 0

		if len(results.Data.Arr) == 0 {
			g.Log().Info(ctx, "Hunter API 返回数据为空")
			break pageLoop
		}

		var rows [][]string
		for _, item := range results.Data.Arr {
			area, country, _ := iploc.Query(ctx, item.IP)
			statusCode := gconv.String(item.StatusCode)

			if !headerPrinted {
				s.out.PrintTableHeader()
				headerPrinted = true
			}
			s.out.PrintTableRow(item.Domain, item.URL, item.WebTitle, item.IP, gconv.String(item.Port), statusCode, country, area)

			rows = append(rows, []string{
				item.Domain,
				item.URL,
				item.WebTitle,
				item.IP,
				gconv.String(item.Port),
				statusCode,
				country,
				area,
			})
			processedCount++

			if !s.cfg.All && processedCount >= s.cfg.Size {
				g.Log().Infof(ctx, "已达到配置的最大获取数量: %d", s.cfg.Size)
				break
			}
		}

		if len(rows) > 0 {
			if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
				g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
			}
		}

		if !s.cfg.All && processedCount >= s.cfg.Size {
			break pageLoop
		}
		pageIndex++
	}

	if headerPrinted {
		s.out.PrintTableFooter()
	}
	return loopErr
}

func (s *Service) buildRequestURL(searchData string, page, size int) string {
	startTime, endTime := s.cfg.GetTimeRange()
	params := url.Values{}
	params.Set("api-key", s.cfg.Key)
	params.Set("search", searchData)
	params.Set("page", gconv.String(page))
	params.Set("page_size", gconv.String(size))
	params.Set("is_web", gconv.String(s.cfg.IsWeb))
	params.Set("start_time", startTime)
	params.Set("end_time", endTime)
	return s.cfg.URL + "?" + params.Encode()
}
