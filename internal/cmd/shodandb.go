package cmd

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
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
	ip, file := opt(parser, "ip"), opt(parser, "file")
	if ip == "" && file == "" {
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
	iploc.Init(ctx)

	out := output.New()
	svc := shodandb.New(out)
	outputFile := createOutputFile("shodandb")
	defer out.Finalize(ctx, outputFile)

	switch {
	case ip != "":
		ipList, err := expandIPOrCIDR(ctx, ip)
		if err != nil {
			return err
		}
		searchShodanDB(ctx, svc, outputFile, ipList)
		return nil
	default:
		lines, err := readFileLines(file)
		if err != nil {
			return err
		}
		var ipList []string
		for _, line := range lines {
			expanded, err := expandIPOrCIDR(ctx, line)
			if err != nil {
				g.Log().Warningf(ctx, "跳过无法解析的条目: %v", err)
				continue
			}
			ipList = append(ipList, expanded...)
		}
		searchShodanDB(ctx, svc, outputFile, ipList)
		return nil
	}
}

// expandIPOrCIDR 将单个 IP 或 CIDR 展开为 IP 列表。
func expandIPOrCIDR(ctx context.Context, value string) ([]string, error) {
	if gstr.Contains(value, "/") {
		ipList, err := generateIPList(value)
		if err != nil {
			return nil, err
		}
		g.Log().Infof(ctx, "CIDR %s 包含 %d 个IP", value, len(ipList))
		return ipList, nil
	}
	if !isIP(value) {
		return nil, gerror.Newf("不是合法 IP 或 CIDR: %s", value)
	}
	return []string{value}, nil
}

func searchShodanDB(ctx context.Context, svc *shodandb.Service, outputFile string, ipList []string) {
	for i, singleIP := range ipList {
		if err := svc.Search(ctx, singleIP, outputFile); err != nil {
			g.Log().Errorf(ctx, "查询 %s 失败: %v", singleIP, err)
		}
		if i < len(ipList)-1 {
			time.Sleep(3 * time.Second)
		}
	}
}
