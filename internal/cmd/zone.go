package cmd

import (
	"context"

	"github.com/gogf/gf/v2/os/gcmd"
	"github.com/kN6jq/gatherSearch/internal/service/config"
	"github.com/kN6jq/gatherSearch/internal/service/iploc"
	"github.com/kN6jq/gatherSearch/internal/service/output"
	"github.com/kN6jq/gatherSearch/internal/service/zone"
)

var zoneCmd = &gcmd.Command{
	Name:  "zone",
	Usage: "gatherSearch zone [options]",
	Brief: "使用 0.zone 搜索企业资产或域名信息",
	Arguments: []gcmd.Argument{
		{Name: "name", Short: "n", Brief: "Enterprise name"},
		{Name: "domain", Short: "d", Brief: "Domain name"},
	},
	Func: runZone,
}

func runZone(ctx context.Context, parser *gcmd.Parser) error {
	cfg, err := config.Get(ctx)
	if err != nil {
		return err
	}
	iploc.Init(ctx)

	name, domain := opt(parser, "name"), opt(parser, "domain")
	if name == "" && domain == "" {
		gcmd.CommandFromCtx(ctx).Print()
		return nil
	}
	if err := config.ValidateKey("0.zone", cfg.Module.Zone.Key); err != nil {
		return err
	}
	if err := config.ValidateURL("0.zone", cfg.Module.Zone.URL); err != nil {
		return err
	}

	out := output.New()
	svc := zone.New(&cfg.Module.Zone, out)

	switch {
	case name != "":
		outputFile := createOutputFile("zone_site")
		defer out.Finalize(ctx, outputFile)
		return svc.SearchSite(ctx, name, outputFile)
	default:
		outputFile := createOutputFile("zone_domain")
		defer out.Finalize(ctx, outputFile)
		return svc.SearchDomain(ctx, domain, outputFile)
	}
}
