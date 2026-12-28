// Package config 负责定位并加载配置文件，必要时生成默认配置。
package config

import (
	"context"
	"net/url"
	"sync"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/kN6jq/gatherSearch/internal/model"
)

const (
	configFileName = "config.yaml"
)

// defaultConfigContent 首次运行时生成的默认配置模板。
const defaultConfigContent = `module:
  fofa:
    url: https://fofa.info/api/v1/search/all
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

// configDir 返回存放 config.yaml 的目录，默认为可执行文件同目录；测试可覆盖。
var configDir = gfile.SelfDir

// Get 返回全局配置单例；首次调用时定位、解析配置文件，若完全不存在则生成默认配置。
func Get(ctx context.Context) (*model.Config, error) {
	once.Do(func() {
		cfg, err = load(ctx)
	})
	return cfg, err
}

// ValidateKey 校验平台 API Key 是否已填写；空值或默认模板占位符（your-*）视为未配置。
func ValidateKey(platform, key string) error {
	k := gstr.Trim(key)
	if k == "" || gstr.HasPrefix(k, "your-") {
		return gerror.Newf("%s API Key 未配置，请在 config.yaml 中填写真实 Key", platform)
	}
	return nil
}

// ValidateURL 校验平台 API 地址是否已填写且为合法的 http/https 地址。
func ValidateURL(platform, rawURL string) error {
	u, err := url.Parse(gstr.Trim(rawURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return gerror.Newf("%s API 地址无效，请在 config.yaml 中配置完整的 http/https URL", platform)
	}
	return nil
}

// Ensure 确保在可执行文件同目录存在 config.yaml，不存在时生成默认模板。
// 启动时调用，保证无参数运行也能完成首次配置初始化。
func Ensure(ctx context.Context) error {
	_, err := ensureConfigFile(ctx)
	return err
}

// configPath 配置文件路径：可执行文件同目录的 config.yaml。
func configPath() string {
	return gfile.Join(configDir(), configFileName)
}

// ensureConfigFile 检查可执行文件同目录的 config.yaml；不存在时生成默认模板，返回最终路径。
func ensureConfigFile(ctx context.Context) (string, error) {
	path := configPath()
	if gfile.Exists(path) {
		return path, nil
	}
	g.Log().Warningf(ctx, "未找到配置文件，正在生成默认配置 %s ...", path)
	if writeErr := gfile.PutContents(path, defaultConfigContent); writeErr != nil {
		return "", gerror.Wrap(writeErr, "生成默认配置文件失败")
	}
	g.Log().Warning(ctx, "已生成默认配置文件 config.yaml，请填写各平台 API Key 后重新运行")
	return path, nil
}

func load(ctx context.Context) (*model.Config, error) {
	path, ensureErr := ensureConfigFile(ctx)
	if ensureErr != nil {
		return nil, ensureErr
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
	if value == nil || value.IsNil() {
		return nil, gerror.Newf("配置文件缺少 module 节点: %s", path)
	}

	c := &model.Config{}
	if scanErr := value.Scan(&c.Module); scanErr != nil {
		return nil, gerror.Wrapf(scanErr, "配置文件格式错误: %s", path)
	}
	if c.Module == (model.ModuleConfig{}) {
		return nil, gerror.Newf("配置文件 module 节点为空: %s", path)
	}
	g.Log().Infof(ctx, "已加载配置文件: %s", path)
	return c, nil
}
