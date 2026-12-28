package model

import (
	"time"

	"github.com/gogf/gf/v2/text/gstr"
)

// Config 对应配置文件顶层结构（config.yaml / manifest/config/config.yaml）。
type Config struct {
	Module ModuleConfig `json:"module"`
}

// ModuleConfig 各平台模块配置。
type ModuleConfig struct {
	Fofa   FofaConfig   `json:"fofa"`
	Hunter HunterConfig `json:"hunter"`
	Shodan ShodanConfig `json:"shodan"`
	Zone   ZoneConfig   `json:"zone"`
}

// FofaConfig FOFA 平台配置。
type FofaConfig struct {
	URL       string `json:"url"`
	Email     string `json:"email"`
	Token     string `json:"token"`
	All       bool   `json:"all"`
	Size      int    `json:"size"`
	BatchSize int    `json:"batchSize"`
	TimeRange string `json:"timeRange"`
}

// HunterConfig Hunter 平台配置。
type HunterConfig struct {
	URL       string `json:"url"`
	Key       string `json:"key"`
	All       bool   `json:"all"`
	Size      int    `json:"size"`
	BatchSize int    `json:"batchSize"`
	IsWeb     int    `json:"isWeb"`
	TimeRange string `json:"timeRange"`
}

// ShodanConfig Shodan 平台配置。
type ShodanConfig struct {
	URL string `json:"url"`
	Key string `json:"key"`
}

// ZoneConfig 0.zone 平台配置。
type ZoneConfig struct {
	URL  string `json:"url"`
	Key  string `json:"key"`
	Size int    `json:"size"`
}

// GetTimeRange 返回 FOFA 时间范围的起始日期(2006-01-02)，空字符串表示不限制。
func (c *FofaConfig) GetTimeRange() string {
	now := time.Now()

	var startTime time.Time
	switch gstr.ToLower(gstr.Trim(c.TimeRange)) {
	case "last_week", "week":
		startTime = now.AddDate(0, 0, -7)
	case "last_month", "month":
		startTime = now.AddDate(0, -1, 0)
	case "half_year":
		startTime = now.AddDate(0, -6, 0)
	case "last_year", "year":
		startTime = now.AddDate(-1, 0, 0)
	default:
		return ""
	}
	return startTime.Format("2006-01-02")
}

// GetTimeRange 返回 Hunter 查询的起止日期，默认最近一年。
func (c *HunterConfig) GetTimeRange() (string, string) {
	now := time.Now()
	endTime := now.Format("2006-01-02")

	var startTime time.Time
	switch c.TimeRange {
	case "month":
		startTime = now.AddDate(0, -1, 0)
	case "half_year":
		startTime = now.AddDate(0, -6, 0)
	case "year":
		startTime = now.AddDate(-1, 0, 0)
	default:
		startTime = now.AddDate(-1, 0, 0)
	}
	return startTime.Format("2006-01-02"), endTime
}
