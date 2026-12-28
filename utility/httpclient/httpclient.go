package httpclient

import (
	"context"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/encoding/gjson"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

var userAgents = []string{
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:121.0) Gecko/20100101 Firefox/121.0",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15",
}

// Get 发送带随机 UA 与超时控制的 GET 请求；result 非空时将其解析为 JSON 结构。
// 返回的 resp 已读取完响应体，调用方可通过 resp.StatusCode 判断 HTTP 状态。
func Get(ctx context.Context, url string, result any) (*gclient.Response, error) {
	client := gclient.New().
		SetTimeout(consts.HTTPTimeout*time.Second).
		SetHeader("User-Agent", userAgents[rand.Intn(len(userAgents))])

	resp, err := client.Get(ctx, url)
	if err != nil {
		return nil, gerror.Wrapf(err, "request failed: %s", url)
	}
	defer resp.Close()

	if result != nil {
		if err := gjson.Unmarshal(resp.ReadAll(), result); err != nil {
			return resp, gerror.Wrapf(err, "parse response failed: %s", url)
		}
	}
	return resp, nil
}
