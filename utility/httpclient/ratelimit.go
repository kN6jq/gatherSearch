package httpclient

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

const maxCooldown = 120 * time.Second

// defaultCooldown 命中限流且无 Retry-After 时的默认冷却时间。
var defaultCooldown = consts.RateLimitCooldown * time.Second

// hostLimiter 按主机（含端口）维护下一次可发请求的时间：
// 顺序调用在间隔不足时等待，并发调用通过互斥锁依次分配时间片，互不重叠。
type hostLimiter struct {
	mu       sync.Mutex
	interval time.Duration
	next     map[string]time.Time
}

func newHostLimiter(interval time.Duration) *hostLimiter {
	return &hostLimiter{
		interval: interval,
		next:     make(map[string]time.Time),
	}
}

var limiter = newHostLimiter(consts.RequestInterval * time.Second)

// SetRequestInterval 设置同一主机的最小请求间隔（<=0 关闭间隔限制），用于测试或运行期调整。
func SetRequestInterval(d time.Duration) {
	limiter.mu.Lock()
	limiter.interval = d
	limiter.mu.Unlock()
}

// wait 为本次请求预留时间片并等待到该时间片，支持 context 取消。
func (l *hostLimiter) wait(ctx context.Context, rawURL string) error {
	host := hostKey(rawURL)
	if host == "" {
		return nil
	}

	l.mu.Lock()
	interval := l.interval
	if interval <= 0 {
		// 间隔关闭时仍需遵守 429/503 冷却。
		next := l.next[host]
		l.mu.Unlock()
		return sleepUntil(ctx, next)
	}
	now := time.Now()
	start := now
	if next := l.next[host]; next.After(start) {
		start = next
	}
	l.next[host] = start.Add(interval)
	l.mu.Unlock()

	return sleepUntil(ctx, start)
}

// cooldown 让指定主机在 d 时间内不再发起新请求，兼容并发预留的时间片。
func (l *hostLimiter) cooldown(rawURL string, d time.Duration) {
	host := hostKey(rawURL)
	if host == "" || d <= 0 {
		return
	}
	until := time.Now().Add(d)
	l.mu.Lock()
	if until.After(l.next[host]) {
		l.next[host] = until
	}
	l.mu.Unlock()
}

// sleepUntil 等待到指定时间，ctx 取消时提前返回错误。
func sleepUntil(ctx context.Context, until time.Time) error {
	if until.IsZero() {
		return nil
	}
	d := time.Until(until)
	if d <= 0 {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// hostKey 提取 "scheme://host:port" 作为限速键；解析失败时返回空串表示不参与限速。
func hostKey(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

// throttleCooldown 根据 HTTP 状态码与 Retry-After 计算冷却时间并应用到对应主机。
// 仅对 429（请求过多）与 503（服务不可用）生效。
func throttleCooldown(ctx context.Context, rawURL string, statusCode int, retryAfter string) {
	if statusCode != 429 && statusCode != 503 {
		return
	}
	d := parseRetryAfter(retryAfter, defaultCooldown)
	limiter.cooldown(rawURL, d)
	g.Log().Warningf(ctx, "请求 %s 收到 HTTP %d，冷却 %.0f 秒后再发起请求", redactURL(rawURL), statusCode, d.Seconds())
}

// parseRetryAfter 解析 Retry-After 响应头（秒数或 HTTP 日期），
// 无法解析时返回 fallback，结果限制在 [0, maxCooldown]。
func parseRetryAfter(value string, fallback time.Duration) time.Duration {
	value = strings.TrimSpace(value)
	d := fallback
	if value != "" {
		if seconds, err := strconv.Atoi(value); err == nil {
			if seconds > 0 {
				d = time.Duration(seconds) * time.Second
			}
		} else if t, err := http.ParseTime(value); err == nil {
			if wait := time.Until(t); wait > 0 {
				d = wait
			}
		}
	}
	if d <= 0 {
		return fallback
	}
	if d > maxCooldown {
		return maxCooldown
	}
	return d
}
