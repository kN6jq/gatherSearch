// Package cmd 定义 gatherSearch 的命令行入口与子命令。
package cmd

import (
	"context"
	"fmt"

	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/kN6jq/gatherSearch/internal/consts"
)

// Main 根命令，子命令在 init 中注册。
var Main = &gcmd.Command{
	Name:  consts.AppName,
	Usage: consts.AppName + " [command] [options]",
	Brief: "gatherSearch - 多平台资产信息收集工具",
	Description: `gatherSearch 是一个信息收集工具，支持从多个平台搜索数据：
- FOFA:   https://fofa.info
- Hunter: https://hunter.qianxin.com
- Shodan: https://www.shodan.io
- Zone:   https://0.zone`,
	Arguments: []gcmd.Argument{
		{Name: "version", Short: "v", Orphan: true, Brief: "显示版本信息"},
	},
	Func: rootRun,
}

func init() {
	if err := Main.AddCommand(fofaCmd, hunterCmd, shodanCmd, shodandbCmd, zoneCmd); err != nil {
		panic(err)
	}
}

func rootRun(ctx context.Context, parser *gcmd.Parser) error {
	if orphanBool(parser, "version") {
		fmt.Printf("%s version %s\n", consts.AppName, consts.Version)
		return nil
	}
	gcmd.CommandFromCtx(ctx).Print()
	return nil
}
