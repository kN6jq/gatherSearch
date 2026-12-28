package main

import (
	"os"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/kN6jq/gatherSearch/internal/cmd"
	"github.com/kN6jq/gatherSearch/internal/service/config"
)

func main() {
	var (
		ctx = gctx.GetInitCtx()
	)
	// 日志统一输出到 stderr，stdout 仅保留表格数据，便于管道处理（如 `| httpx`）。
	g.Log().SetStdoutPrint(false)
	g.Log().SetWriter(os.Stderr)

	// 启动即确保配置文件存在：缺失时在可执行文件同目录生成默认模板。
	// 生成失败不阻塞 -h/-v 等命令，需要配置的子命令会再次报错。
	if err := config.Ensure(ctx); err != nil {
		g.Log().Errorf(ctx, "%v", err)
	}

	if err := cmd.Main.RunWithError(ctx); err != nil {
		g.Log().Errorf(ctx, "%+v", gerror.Wrap(err, "command execute failed"))
		os.Exit(1)
	}
}
