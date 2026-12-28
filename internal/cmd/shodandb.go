package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/service/config"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/internal/service/shodandb"
)

var shodandbCmd = &gcmd.Command{
	Name:  "shodandb",
	Usage: "gatherSearch shodandb [options]",
	Brief: "使用 Shodan InternetDB 查询 IP 开放端口（无需 Key）",
	Arguments: []gcmd.Argument{
		{Name: "ip", Short: "i", Brief: "IP address or CIDR"},
		{Name: "file", Short: "f", Brief: "File name"},
	},
	Func: runShodandb,
}

func runShodandb(ctx context.Context, parser *gcmd.Parser) error {
	if _, err := config.Get(ctx); err != nil {
		return err
	}

	out := output.New()
	svc := shodandb.New(out)
	outputFile := createOutputFile("shodandb")
	defer out.Finalize(ctx, outputFile)

	ip, file := opt(parser, "ip"), opt(parser, "file")
	switch {
	case ip != "":
		ipList := []string{ip}
		if gstr.Contains(ip, "/") {
			var err error
			ipList, err = generateIPList(ip)
			if err != nil {
				return err
			}
			g.Log().Infof(ctx, "CIDR 范围包含 %d 个IP", len(ipList))
		}
		for _, singleIP := range ipList {
			if err := svc.Search(ctx, singleIP, outputFile); err != nil {
				g.Log().Errorf(ctx, "查询 %s 失败: %v", singleIP, err)
			}
			time.Sleep(3 * time.Second)
		}
		return nil
	case file != "":
		lines, err := readFileLines(file)
		if err != nil {
			return err
		}
		for _, line := range lines {
			if !isIP(line) {
				continue
			}
			if err := svc.Search(ctx, line, outputFile); err != nil {
				g.Log().Errorf(ctx, "查询 %s 失败: %v", line, err)
			}
			time.Sleep(3 * time.Second)
		}
		return nil
	default:
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
}
