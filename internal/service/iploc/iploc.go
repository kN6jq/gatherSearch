// Package iploc 提供基于纯真 IP 库（qqwry.dat）的 IP 归属地查询。
package iploc

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/consts"
	"github.com/kN6jq/gatherSearch/utility/qqwry"
)

var (
	once      sync.Once
	dataReady bool
	initErr   error
	// selfDir 返回可执行文件所在目录，测试中可覆盖。
	selfDir = gfile.SelfDir
)

// qqwryPath 返回 IP 库路径：仅认可执行文件同目录下的 qqwry.dat。
func qqwryPath() string {
	return gfile.Join(selfDir(), consts.QQwryFileName)
}

func initQQwry(ctx context.Context) {
	p := qqwryPath()
	if !gfile.Exists(p) {
		g.Log().Warningf(ctx, "未找到 %s（需与可执行文件同目录），不输出国家/区域信息；请前往 https://github.com/FW27623/qqwry 下载 qqwry.dat 放到可执行文件同目录", p)
		return
	}
	qqwry.IPData.FilePath = p
	if err := qqwry.IPData.InitIPData(); err != nil {
		initErr = err
		g.Log().Warningf(ctx, "加载 IP 数据库失败(%s): %v，不输出国家/区域信息", p, err)
		return
	}
	dataReady = true
	g.Log().Infof(ctx, "已加载 IP 数据库: %s", p)
}

// Init 在程序启动/子命令执行前加载 IP 数据库，缺失或损坏时提示一次。
// 多次调用幂等；Query 内部也会调用，兼容直接使用服务层的场景。
func Init(ctx context.Context) {
	once.Do(func() { initQQwry(ctx) })
}

// Query 查询 IP 归属地，返回区域、国家及是否云厂商/数据中心标识。
// 未找到 IP 库或查询异常时返回空字符串，不影响主流程。
func Query(ctx context.Context, ip string) (area string, country string, isCloud bool) {
	if gstr.Trim(ip) == "" {
		return "", "", false
	}

	Init(ctx)
	if initErr != nil || !dataReady {
		return "", "", false
	}

	defer func() {
		if r := recover(); r != nil {
			g.Log().Warningf(ctx, "IP 地理位置查询发生错误: %v", r)
			area, country, isCloud = "", "", false
		}
	}()

	result := qqwry.NewQQwry().Find(ip)
	if result.Country == "" && result.Area == "" {
		return "", "", false
	}

	isCloud = gstr.Contains(result.Area, "云") ||
		gstr.Contains(result.Area, "数据中心") ||
		gstr.Contains(result.Area, "cloud")

	return result.Area, result.Country, isCloud
}
