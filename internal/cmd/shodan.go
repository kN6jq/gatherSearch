package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/service/config"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/internal/service/shodan"
)

var shodanCmd = &gcmd.Command{
	Name:  "shodan",
	Usage: "gatherSearch shodan [options]",
	Brief: "使用 Shodan 查询域名 DNS 或 IP 主机信息",
	Arguments: []gcmd.Argument{
		{Name: "domain", Short: "d", Brief: "Domain name"},
		{Name: "ip", Short: "i", Brief: "IP address or CIDR"},
		{Name: "file", Short: "f", Brief: "File name"},
	},
	Func: runShodan,
}

func runShodan(ctx context.Context, parser *gcmd.Parser) error {
	cfg, err := config.Get(ctx)
	if err != nil {
		return err
	}
	iploc.Init(ctx)

	domain, ip, file := opt(parser, "domain"), opt(parser, "ip"), opt(parser, "file")
	if domain == "" && ip == "" && file == "" {
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
	if err := config.ValidateKey("Shodan", cfg.Module.Shodan.Key); err != nil {
		return err
	}
	if err := config.ValidateURL("Shodan", cfg.Module.Shodan.URL); err != nil {
		return err
	}

	out := output.New()
	svc := shodan.New(&cfg.Module.Shodan, out)
	outputFile := createOutputFile("shodan")
	defer out.Finalize(ctx, outputFile)

	switch {
	case domain != "":
		return svc.Search(ctx, domain, outputFile)
	case ip != "":
		ipList, err := expandIPOrCIDR(ctx, ip)
		if err != nil {
			return err
		}
		searchShodanIPs(ctx, svc, outputFile, ipList)
		return nil
	default:
		lines, err := readFileLines(file)
		if err != nil {
			return err
		}
		for i, line := range lines {
			searchShodanLine(ctx, svc, outputFile, line)
			if i < len(lines)-1 {
				time.Sleep(3 * time.Second)
			}
		}
		return nil
	}
}

// searchShodanLine 按条目类型分派：IP 走主机接口，CIDR 展开后逐个查询，其余按域名走 DNS 接口。
func searchShodanLine(ctx context.Context, svc *shodan.Service, outputFile, line string) {
	if isIP(line) {
		if err := svc.SearchIP(ctx, line, outputFile); err != nil {
			g.Log().Errorf(ctx, "搜索失败: %v", err)
		}
		return
	}
	if gstr.Contains(line, "/") {
		ipList, err := expandIPOrCIDR(ctx, line)
		if err != nil {
			g.Log().Errorf(ctx, "搜索失败: %v", err)
			return
		}
		searchShodanIPs(ctx, svc, outputFile, ipList)
		return
	}
	if err := svc.Search(ctx, line, outputFile); err != nil {
		g.Log().Errorf(ctx, "搜索失败: %v", err)
	}
}

// searchShodanIPs 依次查询 IP 列表，条目间休眠避免触发限流。
func searchShodanIPs(ctx context.Context, svc *shodan.Service, outputFile string, ipList []string) {
	for i, singleIP := range ipList {
		if err := svc.SearchIP(ctx, singleIP, outputFile); err != nil {
			g.Log().Errorf(ctx, "搜索失败: %v", err)
		}
		if i < len(ipList)-1 {
			time.Sleep(3 * time.Second)
		}
	}
}
