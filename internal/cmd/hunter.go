package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/kN6jq/gatherSearch/internal/service/config"
	"github.com/kN6jq/gatherSearch/internal/service/hunter"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
)

var hunterCmd = &gcmd.Command{
	Name:  "hunter",
	Usage: "gatherSearch hunter [options]",
	Brief: "使用 Hunter 平台搜索资产",
	Arguments: []gcmd.Argument{
		{Name: "domain", Short: "d", Brief: "Domain name"},
		{Name: "ip", Short: "i", Brief: "IP address"},
		{Name: "file", Short: "f", Brief: "File name"},
		{Name: "custom", Short: "c", Orphan: true, Brief: "Custom query"},
	},
	Func: runHunter,
}

func runHunter(ctx context.Context, parser *gcmd.Parser) error {
	cfg, err := config.Get(ctx)
	if err != nil {
		return err
	}
	iploc.Init(ctx)

	domain, ip, file, custom := opt(parser, "domain"), opt(parser, "ip"), opt(parser, "file"), orphanBool(parser, "custom")
	if domain == "" && ip == "" && file == "" {
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
	if err := config.ValidateKey("Hunter", cfg.Module.Hunter.Key); err != nil {
		return err
	}
	if err := config.ValidateURL("Hunter", cfg.Module.Hunter.URL); err != nil {
		return err
	}

	out := output.New()
	svc := hunter.New(&cfg.Module.Hunter, out)
	outputFile := createOutputFile("hunter")
	defer out.Finalize(ctx, outputFile)

	switch {
	case domain != "":
		return svc.Search(ctx, fmt.Sprintf(`domain.suffix="%s"`, domain), outputFile)
	case ip != "":
		return svc.Search(ctx, fmt.Sprintf(`ip="%s"`, ip), outputFile)
	default:
		runHunterWithFile(ctx, svc, outputFile, file, custom)
		return nil
	}
}

func runHunterWithFile(ctx context.Context, svc *hunter.Service, outputFile, file string, custom bool) {
	lines, err := readFileLines(file)
	if err != nil {
		g.Log().Errorf(ctx, "读取文件失败: %v", err)
		return
	}

	if custom {
		g.Log().Info(ctx, "使用自定义搜索语法,请确保文件中每行都是搜索语法")
		for i, line := range lines {
			g.Log().Info(ctx, "正在搜索自定义语法: ", line)
			if err := svc.Search(ctx, line, outputFile); err != nil {
				g.Log().Errorf(ctx, "搜索失败: %v", err)
			}
			if i < len(lines)-1 {
				time.Sleep(3 * time.Second)
			}
		}
		return
	}

	var ipData, domainData []string
	for _, line := range lines {
		if isIP(line) {
			ipData = append(ipData, fmt.Sprintf(`ip="%s"`, line))
		} else {
			domainData = append(domainData, fmt.Sprintf(`domain.suffix="%s"`, line))
		}
	}
	cfg, err := config.Get(ctx)
	if err != nil {
		g.Log().Errorf(ctx, "加载配置失败: %v", err)
		return
	}
	runBatchSearch(ctx, ipData, cfg.Module.Hunter.BatchSize, func(q string) error {
		return svc.Search(ctx, q, outputFile)
	})
	runBatchSearch(ctx, domainData, 1, func(q string) error {
		return svc.Search(ctx, q, outputFile)
	})
}
