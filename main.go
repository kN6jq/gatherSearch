package main

import (
	"os"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/kN6jq/gatherSearch/internal/cmd"
)

func main() {
	var (
		ctx = gctx.GetInitCtx()
	)
	// 日志统一输出到 stderr，stdout 仅保留表格数据，便于管道处理（如 `| httpx`）。
	g.Log().SetStdoutPrint(false)
	g.Log().SetWriter(os.Stderr)

	if err := cmd.Main.RunWithError(ctx); err != nil {
		g.Log().Errorf(ctx, "%+v", gerror.Wrap(err, "command execute failed"))
	}
}
