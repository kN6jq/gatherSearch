package model

// FofaResponse FOFA API 响应。
type FofaResponse struct {
	Error           bool          `json:"error"`
	ErrMsg          string        `json:"errmsg"`
	ConsumedFpoint  int           `json:"consumed_fpoint"`
	RequiredFpoints int           `json:"required_fpoints"`
	Size            int           `json:"size"`
	Page            int           `json:"page"`
	Mode            string        `json:"mode"`
	Query           string        `json:"query"`
	Results         []interface{} `json:"results"`
}

// HunterResponse Hunter API 响应。
type HunterResponse struct {
	Code    int                `json:"code"`
	Message string             `json:"message"`
	Data    HunterResponseData `json:"data"`
}

// HunterResponseData Hunter API 响应数据体。
type HunterResponseData struct {
	Total        int          `json:"total"`
	Arr          []HunterItem `json:"arr"`
	ConsumeQuota string       `json:"consume_quota"`
	RestQuota    string       `json:"rest_quota"`
	AccountType  string       `json:"account_type"`
}

// HunterItem Hunter 资产条目。
// port/status_code 在不同版本接口中可能为数字或字符串，统一用 any 接收后转字符串。
type HunterItem struct {
	Domain     string `json:"domain"`
	URL        string `json:"url"`
	IP         string `json:"ip"`
	Port       any    `json:"port"`
	WebTitle   string `json:"web_title"`
	Protocol   string `json:"protocol"`
	StatusCode any    `json:"status_code"`
}

// ShodanDNSResponse Shodan DNS 接口响应。
type ShodanDNSResponse struct {
	Domain     string     `json:"domain"`
	Tags       []string   `json:"tags"`
	Subdomains []string   `json:"subdomains"`
	Data       []DataItem `json:"data"`
	More       bool       `json:"more"`
}

// DataItem Shodan DNS 记录。
type DataItem struct {
	Tags      []string `json:"tags"`
	Subdomain string   `json:"subdomain"`
	Type      string   `json:"type"`
	Ports     []int    `json:"ports"`
	Value     string   `json:"value"`
	LastSeen  string   `json:"last_seen"`
}

// ShodanHostResponse Shodan 主机查询接口（/shodan/host/{ip}）响应。
type ShodanHostResponse struct {
	IP          string             `json:"ip_str"`
	Hostnames   []string           `json:"hostnames"`
	Domains     []string           `json:"domains"`
	Ports       []int              `json:"ports"`
	CountryName string             `json:"country_name"`
	City        string             `json:"city"`
	Org         string             `json:"org"`
	OS          string             `json:"os"`
	Data        []ShodanHostBanner `json:"data"`
}

// ShodanHostBanner Shodan 主机查询中的单个服务 Banner。
type ShodanHostBanner struct {
	Port      int         `json:"port"`
	Transport string      `json:"transport"`
	Product   string      `json:"product"`
	Title     string      `json:"title"`
	HTTP      *ShodanHTTP `json:"http"`
	Hostnames []string    `json:"hostnames"`
	Domains   []string    `json:"domains"`
}

// ShodanHTTP Shodan 服务 Banner 中的 HTTP 信息。
type ShodanHTTP struct {
	Title  string `json:"title"`
	Host   string `json:"host"`
	Status any    `json:"status"`
}

// ShodanDBResponse Shodan InternetDB 响应。
type ShodanDBResponse struct {
	Cpes      []string      `json:"cpes"`
	Hostnames []interface{} `json:"hostnames"`
	IP        string        `json:"ip"`
	Ports     []int         `json:"ports"`
	Tags      []string      `json:"tags"`
	Vulns     []string      `json:"vulns"`
}

// ZoneRequest 0.zone 查询请求体（POST JSON）。
type ZoneRequest struct {
	Query     string `json:"query"`
	QueryType string `json:"query_type"`
	Page      int    `json:"page"`
	Pagesize  int    `json:"pagesize"`
	ZoneKeyID string `json:"zone_key_id"`
}

// ZoneSiteResponse 0.zone 企业资产查询响应。
type ZoneSiteResponse struct {
	Code     int            `json:"code"`
	Message  string         `json:"message"`
	Sort     any            `json:"sort"`
	Page     int            `json:"page"`
	Pagesize int            `json:"pagesize"`
	Total    any            `json:"total"`
	Data     []ZoneSiteData `json:"data"`
}

// ZoneSiteData 0.zone 站点数据（port/status_code 可能为数字或字符串）。
type ZoneSiteData struct {
	Url         string `json:"url"`
	Title       string `json:"title"`
	Status_code any    `json:"status_code"`
	Ip          string `json:"ip"`
	Port        any    `json:"port"`
}

// ZoneDomainResponse 0.zone 域名查询响应。
type ZoneDomainResponse struct {
	Code     int              `json:"code"`
	Message  string           `json:"message"`
	Sort     any              `json:"sort"`
	Page     int              `json:"page"`
	Pagesize int              `json:"pagesize"`
	Total    any              `json:"total"`
	Data     []ZoneDomainData `json:"data"`
}

// ZoneDomainData 0.zone 域名数据。
type ZoneDomainData struct {
	Domain string  `json:"domain"`
	Url    string  `json:"url"`
	Msg    ZoneMsg `json:"msg"`
}

// ZoneMsg 0.zone 附加信息。
type ZoneMsg struct {
	Ip string `json:"ip"`
}
