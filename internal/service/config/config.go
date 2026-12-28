// Package config 负责定位并加载配置文件，必要时生成默认配置。
package config

import (
	"context"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/kN6jq/gatherSearch/internal/model"
)

const (
	configFileName = "config.yaml"
)

// defaultConfigContent 首次运行时生成的默认配置模板。
const defaultConfigContent = `module:
  fofa:
    url: https://fofa.info/api/v1/search/all
    email: your-email@example.com
    token: your-fofa-token
    all: false
    size: 1000
    batchSize: 10
    # 查询时间范围: last_week(最近一周) / last_month(最近一个月) / half_year(最近半年) / last_year(最近一年) / all(全部)
    timeRange: all
  hunter:
    url: https://hunter.qianxin.com/openApi/search
    key: your-hunter-key
    all: false
    size: 1000
    batchSize: 5
    isWeb: 3
    timeRange: year
  shodan:
    url: https://api.shodan.io/
    key: your-shodan-key
  zone:
    url: https://0.zone/api/data/
    key: your-zone-key
    size: 10000
`

var (
	once sync.Once
	cfg  *model.Config
	err  error
)

// Get 返回全局配置单例；首次调用时定位、解析配置文件，若完全不存在则生成默认配置。
func Get(ctx context.Context) (*model.Config, error) {
	once.Do(func() {
		cfg, err = load(ctx)
	})
	return cfg, err
}

func load(ctx context.Context) (*model.Config, error) {
	path := findConfigFile()
	if path == "" {
		path = gfile.Join(gfile.Pwd(), configFileName)
		g.Log().Warningf(ctx, "未找到配置文件，正在生成默认配置 %s ...", configFileName)
		if writeErr := gfile.PutContents(path, defaultConfigContent); writeErr != nil {
			return nil, gerror.Wrap(writeErr, "生成默认配置文件失败")
		}
		g.Log().Warning(ctx, "已生成默认配置文件 config.yaml，请填写各平台 API Key 后重新运行")
	}

	adapter, ok := g.Cfg().GetAdapter().(*gcfg.AdapterFile)
	if !ok {
		return nil, gerror.New("不支持的配置适配器类型")
	}
	adapter.SetFileName(path)

	value, getErr := g.Cfg().Get(ctx, "module")
	if getErr != nil {
		return nil, gerror.Wrapf(getErr, "解析配置文件失败: %s", path)
	}

	c := &model.Config{}
	if scanErr := value.Scan(&c.Module); scanErr != nil {
		return nil, gerror.Wrapf(scanErr, "配置文件格式错误: %s", path)
	}
	g.Log().Infof(ctx, "已加载配置文件: %s", path)
	return c, nil
}

// findConfigFile 按优先级查找配置文件：
// 当前工作目录 → 可执行文件目录 → 两者下的 manifest/config 目录。
func findConfigFile() string {
	var candidates []string
	add := func(dir string) {
		candidates = append(candidates,
			gfile.Join(dir, configFileName),
			gfile.Join(dir, "manifest", "config", configFileName),
		)
	}
	add(gfile.Pwd())
	add(gfile.SelfDir())
	for _, p := range candidates {
		if gfile.Exists(p) {
			return p
		}
	}
	return ""
}
