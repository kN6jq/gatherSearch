package httpclient

import (
	"context"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

var (
	userAgents = []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
	}
	sharedTransport = newSharedTransport()

	// requestTimeout 单个 HTTP 请求的总超时（含连接、等待响应与读取响应体），测试可覆盖。
	requestTimeout = consts.HTTPTimeout * time.Second
)

// newSharedTransport 构造进程级共享连接池；保留默认的 TLS 证书校验与长连接复用，
// 避免每次请求新建 gclient 导致无法复用连接且默认跳过证书校验。
func newSharedTransport() *http.Transport {
	if defaultTransport, ok := http.DefaultTransport.(*http.Transport); ok {
		tr := defaultTransport.Clone()
		tr.MaxIdleConns = 50
		tr.MaxIdleConnsPerHost = 20
		tr.IdleConnTimeout = 90 * time.Second
		return tr
	}
	return &http.Transport{
		MaxIdleConns:          50,
		MaxIdleConnsPerHost:   20,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		ForceAttemptHTTP2:     true,
	}
}

// Get 发送带随机 UA 与超时控制的 GET 请求；result 非空且响应为 200 时将其解析为 JSON 结构。
// 返回的 resp 已读取完响应体，调用方可通过 resp.StatusCode 判断 HTTP 状态。
// 请求前先经过按主机限速器，避免并发或短时间连续请求触发平台限流。
func Get(ctx context.Context, url string, result any) (*gclient.Response, error) {
	if err := limiter.wait(ctx, url); err != nil {
		return nil, gerror.Wrap(err, "request failed")
	}
	resp, err := newClient().Get(ctx, url)
	return handleResponse(ctx, resp, err, url, result)
}

// PostJSON 以 application/json 发送带随机 UA 与超时控制的 POST 请求；
// result 非空且响应为 200 时将其解析为 JSON 结构。返回的 resp 已读取完响应体。
// 请求前先经过按主机限速器，避免并发或短时间连续请求触发平台限流。
func PostJSON(ctx context.Context, url string, payload any, result any) (*gclient.Response, error) {
	if err := limiter.wait(ctx, url); err != nil {
		return nil, gerror.Wrap(err, "request failed")
	}
	resp, err := newClient().ContentJson().Post(ctx, url, payload)
	return handleResponse(ctx, resp, err, url, result)
}

func newClient() *gclient.Client {
	return gclient.NewWithHttpClient(&http.Client{
		Transport: sharedTransport,
		Timeout:   requestTimeout,
	}).SetHeader("User-Agent", userAgents[rand.Intn(len(userAgents))])
}

func handleResponse(ctx context.Context, resp *gclient.Response, err error, url string, result any) (*gclient.Response, error) {
	if err != nil {
		// gclient 的底层错误自带完整 URL（含查询参数），需一并脱敏。
		msg := strings.ReplaceAll(err.Error(), url, redactURL(url))
		return nil, gerror.Newf("request failed: %s", msg)
	}
	defer resp.Close()

	// 读取完整响应体以释放连接（保证连接池复用）；非 200 不解析 JSON，
	// 避免 HTML 错误页解析失败掩盖真实状态码。
	body := resp.ReadAll()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		throttleCooldown(ctx, url, resp.StatusCode, resp.Header.Get("Retry-After"))
	}
	if result != nil && resp.StatusCode == http.StatusOK {
		if err := gjson.Unmarshal(body, result); err != nil {
			return resp, gerror.Wrapf(err, "parse response failed: %s", redactURL(url))
		}
	}
	return resp, nil
}

// redactURL 去掉查询参数，避免 key/token/api-key 等敏感信息进入错误日志。
func redactURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		if i := strings.IndexByte(raw, '?'); i >= 0 {
			return raw[:i]
		}
		return raw
	}
	return u.Scheme + "://" + u.Host + u.Path
}
