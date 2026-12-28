package consts

const (
	// AppName 应用名称。
	AppName = "gatherSearch"
	// Version 应用版本号。
	Version = "2.0.0"

	// ResultsDir 结果输出目录。
	ResultsDir = "results"
	// QQwryFileName 纯真 IP 库文件名。
	QQwryFileName = "qqwry.dat"

	// HTTPTimeout 单个 HTTP 请求超时时间（秒），与 gatherNuclei 的 20 秒保持一致。
	HTTPTimeout = 20 // 秒
	// RequestInterval 同一主机两次请求的最小间隔（秒），避免短时间大量请求被平台限流拦截。
	RequestInterval = 1 // 秒
	// RateLimitCooldown 命中 HTTP 429/503 且响应头无 Retry-After 时的默认冷却时间（秒）。
	RateLimitCooldown = 10 // 秒
)

// TableHeaders 终端表格与 XLSX 输出列，顺序需保持一致：
// 域名、URL、标题、IP、端口、状态码、国家、区域
var TableHeaders = []string{"域名", "URL", "标题", "IP", "端口", "状态码", "国家", "区域"}
