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
)

// candidatePaths 按优先级返回 qqwry.dat 的候选路径：
// 当前工作目录 → 可执行文件目录 → 两者的 resource 子目录。
func candidatePaths() []string {
	var paths []string
	add := func(dir string) {
		paths = append(paths,
			gfile.Join(dir, consts.QQwryFileName),
			gfile.Join(dir, "resource", consts.QQwryFileName),
		)
	}
	add(gfile.Pwd())
	add(gfile.SelfDir())
	return paths
}

func initQQwry(ctx context.Context) {
	for _, p := range candidatePaths() {
		if !gfile.Exists(p) {
			continue
		}
		qqwry.IPData.FilePath = p
		if err := qqwry.IPData.InitIPData(); err != nil {
			initErr = err
			g.Log().Warningf(ctx, "初始化 IP 数据库失败(%s): %v", p, err)
			return
		}
		dataReady = true
		return
	}
	g.Log().Warningf(ctx, "未找到 %s，IP 归属地信息将为空", consts.QQwryFileName)
}

// Query 查询 IP 归属地，返回区域、国家及是否云厂商/数据中心标识。
// 未找到 IP 库或查询异常时返回空字符串，不影响主流程。
func Query(ctx context.Context, ip string) (area string, country string, isCloud bool) {
	if gstr.Trim(ip) == "" {
		return "", "", false
	}

	once.Do(func() { initQQwry(ctx) })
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
