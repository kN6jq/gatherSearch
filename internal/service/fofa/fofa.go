// Package fofa 实现 FOFA 平台资产搜索。
package fofa

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"time"

	"github.com/gogf/gf/v2/encoding/gbase64"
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
	pageSize   = 100
	maxRetries = 5 // 单页最大重试次数，避免无限重试卡死
)

// requestDelay 每页查询间隔，测试中可置 0。
var requestDelay = 3 * time.Second

// timeConditionPattern 用于检测查询语句中是否已自带时间过滤条件（支持双引号/单引号/无引号）。
var timeConditionPattern = regexp.MustCompile(`(?i)\b(after|before)\s*=\s*["']?\s*\d`)

// Service FOFA 搜索服务。
type Service struct {
	cfg *model.FofaConfig
	out *output.Service
}

// New 创建 FOFA 搜索服务。
func New(cfg *model.FofaConfig, out *output.Service) *Service {
	return &Service{cfg: cfg, out: out}
}

// Search 按查询语法检索并分页拉取结果，实时写入 filename 对应的 JSONL。
func (s *Service) Search(ctx context.Context, query string, filename string) error {
	query = s.applyTimeRange(ctx, query)
	g.Log().Infof(ctx, "Fofa 查询语句: %s", query)

	// FOFA 的 qbase64 参数要求标准 Base64（含 + /），不能用 URL-safe 变体；
	// 中文查询经 URL-safe 编码会把 "/" 变成 "_"，FOFA 解码后语句损坏导致查不到数据。
	// 由 buildRequestURL 通过 url.Values 统一完成 query 转义。
	search := gbase64.EncodeToString([]byte(query))

	// 探针直接按 pageSize 拉取第 1 页：同时拿到总数与首页数据，避免重复请求首页。
	testURL := s.buildRequestURL(search, 1, pageSize)
	var testResults model.FofaResponse
	resp, err := httpclient.Get(ctx, testURL, &testResults)
	if err != nil {
		return gerror.Wrap(err, "Fofa 请求失败")
	}
	if resp.StatusCode != http.StatusOK {
		return gerror.Newf("Fofa API 返回 HTTP %d", resp.StatusCode)
	}
	if testResults.Error {
		return gerror.Newf("Fofa API 返回错误: %s", testResults.ErrMsg)
	}

	total := testResults.Size
	g.Log().Infof(ctx, "共搜索到数据: %d 个", total)
	if total == 0 {
		return nil
	}

	maxResults := total
	if !s.cfg.All && s.cfg.Size < maxResults {
		maxResults = s.cfg.Size
		g.Log().Infof(ctx, "根据配置限制，将只获取 %d 条数据", maxResults)
	}

	processedCount := 0
	skippedCount := 0
	pageIndex := 1
	totalPages := (maxResults + pageSize - 1) / pageSize
	var fetchErr error
	headerPrinted := false
	firstPage := &testResults

	for processedCount < maxResults {
		var results *model.FofaResponse
		if pageIndex == 1 && firstPage != nil {
			results = firstPage
			firstPage = nil
		} else {
			results, err = s.fetchPage(ctx, search, pageIndex, totalPages, processedCount, maxResults)
			if err != nil {
				g.Log().Warningf(ctx, "%v，终止该查询", err)
				fetchErr = err
				break
			}
		}

		var rows [][]string
		for _, item := range results.Results {
			result, ok := item.([]interface{})
			if !ok || len(result) < 5 {
				skippedCount++
				continue
			}
			domain := gconv.String(result[0])
			host := gconv.String(result[1])
			title := gconv.String(result[2])
			ip := gconv.String(result[3])
			port := gconv.String(result[4])

			area, country, _ := iploc.Query(ctx, ip)

			if !headerPrinted {
				s.out.PrintTableHeader()
				headerPrinted = true
			}
			s.out.PrintTableRow(domain, host, title, ip, port, "", country, area)

			rows = append(rows, []string{domain, host, title, ip, port, "", country, area})
			processedCount++

			if !s.cfg.All && processedCount >= s.cfg.Size {
				break
			}
		}

		if len(rows) > 0 {
			if saveErr := s.out.SaveToJSON(ctx, filename, rows); saveErr != nil {
				g.Log().Errorf(ctx, "保存JSON文件时发生错误: %v", saveErr)
			}
		}

		if !s.cfg.All && processedCount >= s.cfg.Size {
			break
		}
		if len(results.Results) == 0 {
			g.Log().Infof(ctx, "第 %d 页返回空结果，已获取全部数据", pageIndex)
			break
		}
		pageIndex++
	}

	g.Log().Infof(ctx, "查询完成，共处理 %d 条数据", processedCount)
	if skippedCount > 0 {
		g.Log().Warningf(ctx, "有 %d 条 FOFA 返回结果格式异常（列数不足 5），已跳过", skippedCount)
	}
	if headerPrinted {
		s.out.PrintTableFooter()
	}
	return fetchErr
}

// fetchPage 拉取单页数据，失败时按 maxRetries 有限重试。
func (s *Service) fetchPage(ctx context.Context, search string, pageIndex, totalPages, processedCount, maxResults int) (*model.FofaResponse, error) {
	for retry := 1; retry <= maxRetries; retry++ {
		time.Sleep(requestDelay)

		reqURL := s.buildRequestURL(search, pageIndex, pageSize)
		g.Log().Infof(ctx, "正在获取第 %d/%d 页数据 (已处理 %d/%d)...", pageIndex, totalPages, processedCount, maxResults)

		var results model.FofaResponse
		resp, err := httpclient.Get(ctx, reqURL, &results)
		if err != nil {
			g.Log().Warningf(ctx, "Fofa API 请求失败 (重试 %d/%d): %v", retry, maxRetries, err)
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			g.Log().Warningf(ctx, "Fofa API 请求过于频繁，触发限流 (重试 %d/%d)...", retry, maxRetries)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			g.Log().Warningf(ctx, "Fofa API 请求失败: HTTP %d (重试 %d/%d)", resp.StatusCode, retry, maxRetries)
			continue
		}
		if results.Error {
			return nil, gerror.Newf("Fofa API 返回错误: %s", results.ErrMsg)
		}
		return &results, nil
	}
	return nil, gerror.Newf("第 %d 页重试 %d 次仍失败", pageIndex, maxRetries)
}

func hasTimeCondition(query string) bool {
	return timeConditionPattern.MatchString(query)
}

// applyTimeRange 根据配置的 timeRange 在查询语句上追加 after="YYYY-MM-DD" 时间过滤条件。
// FOFA API v1 不支持网页端的 filter_type 参数（传了会被忽略），只能通过查询语法实现时间过滤；
// 若语句中已自带 after/before 条件，则以语句为准，忽略配置的 timeRange。
func (s *Service) applyTimeRange(ctx context.Context, query string) string {
	startTime := s.cfg.GetTimeRange()
	if startTime == "" {
		return query
	}

	query = gstr.Trim(query)
	if query == "" {
		return fmt.Sprintf(`after="%s"`, startTime)
	}
	if hasTimeCondition(query) {
		g.Log().Infof(ctx, "查询语句已自带时间条件，忽略配置文件中的 timeRange=%s", s.cfg.TimeRange)
		return query
	}
	// 用括号包裹原语句，避免 "||" 与 "&&" 的优先级问题
	return fmt.Sprintf(`(%s) && after="%s"`, query, startTime)
}

func (s *Service) buildRequestURL(search string, page, size int) string {
	params := url.Values{}
	params.Set("full", "false")
	params.Set("fields", "domain,host,title,ip,port")
	params.Set("page", gconv.String(page))
	params.Set("size", gconv.String(size))
	params.Set("key", s.cfg.Token)
	params.Set("qbase64", search)
	return s.cfg.URL + "?" + params.Encode()
}
