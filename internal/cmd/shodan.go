package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/kN6jq/gatherSearch/internal/service/config"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/internal/service/shodan"
)

var shodanCmd = &gcmd.Command{
	Name:  "shodan",
	Usage: "gatherSearch shodan [options]",
	Brief: "使用 Shodan 查询域名 DNS 信息",
	Arguments: []gcmd.Argument{
		{Name: "domain", Short: "d", Brief: "Domain name"},
		{Name: "file", Short: "f", Brief: "File name"},
	},
	Func: runShodan,
}

func runShodan(ctx context.Context, parser *gcmd.Parser) error {
	cfg, err := config.Get(ctx)
	if err != nil {
		return err
	}

	out := output.New()
	svc := shodan.New(&cfg.Module.Shodan, out)
	outputFile := createOutputFile("shodan")
	defer out.Finalize(ctx, outputFile)

	domain, file := opt(parser, "domain"), opt(parser, "file")
	switch {
	case domain != "":
		return svc.Search(ctx, domain, outputFile)
	case file != "":
		lines, err := readFileLines(file)
		if err != nil {
			return err
		}
		for _, line := range lines {
			if err := svc.Search(ctx, line, outputFile); err != nil {
				g.Log().Errorf(ctx, "搜索失败: %v", err)
			}
			time.Sleep(3 * time.Second)
		}
		return nil
	default:
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
}
