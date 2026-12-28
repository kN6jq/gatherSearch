# gatherSearch

基于 [GoFrame v2](https://goframe.org) 重构的多平台资产信息收集命令行工具。集成 FOFA、Hunter、Shodan、Shodan InternetDB、0.zone 等搜索引擎，支持单目标与批量查询，结果实时落盘并导出为 XLSX，同时内置纯真 IP 库输出归属地与区域。

> 仅面向安全研究与授权测试，详见文末免责声明。

## 功能特性

- 五个子命令：`fofa`、`hunter`、`shodan`、`shodandb`、`zone`
- 支持域名 / IP / CIDR / 批量文件（自动区分 IP 与域名）/ 自定义语法（`-c`）
- FOFA、Hunter 支持按配置限制数量或获取全部结果并自动翻页，内置限流与有限次重试
- FOFA 支持按 `timeRange` 自动追加时间过滤；Hunter 自动携带起止时间
- 查询过程实时写入 JSONL，结束后自动转为 XLSX 并删除中间文件
- 内置 `qqwry.dat`，输出「国家 / 区域」两列
- 日志输出到 stderr，stdout 仅保留表格数据，方便管道组合（如 `| httpx --title --status-code`）

## 环境要求

- Go 1.25+
- [GoFrame CLI](https://goframe.org/docs/cli)（可选，用于 `gf build` 交叉编译、`gf run` 等辅助命令）

## 安装

```bash
git clone https://github.com/kN6jq/gatherSearch.git
cd gatherSearch
go build -o gatherSearch .
```

也可以直接安装：

```bash
go install github.com/kN6jq/gatherSearch@latest
```

跨平台编译（使用 GoFrame CLI，配置在 `hack/config.yaml`）：

```bash
gf build
```

一次产出 64 位三平台共 6 个可执行文件，输出在 `bin/{system}_{arch}/`：

| 平台 | 架构 | 产物 |
| --- | --- | --- |
| Windows | amd64 / arm64 | `bin/windows_amd64/gatherSearch.exe`、`bin/windows_arm64/gatherSearch.exe` |
| Linux | amd64 / arm64 | `bin/linux_amd64/gatherSearch`、`bin/linux_arm64/gatherSearch` |
| macOS | amd64 / arm64 | `bin/darwin_amd64/gatherSearch`、`bin/darwin_arm64/gatherSearch` |

只编译单个平台时可临时覆盖参数，例如 `gf build -s windows -a amd64`。产物目录 `bin/` 已被 `.gitignore` 忽略。

## 配置

配置模板位于 `manifest/config/config.yaml`，首次运行会自动加载。程序按以下优先级查找配置：

1. 当前工作目录 `config.yaml`（推荐：复制模板后填写真实 Key，已被 `.gitignore` 忽略）
2. 可执行文件所在目录 `config.yaml`
3. 上述两个目录下的 `manifest/config/config.yaml`

```bash
cp manifest/config/config.yaml config.yaml
```

若完全找不到配置文件，会在当前目录自动生成一份默认 `config.yaml`。

配置项说明（均位于 `module` 下）：

| 配置项 | 说明 |
| --- | --- |
| `fofa.email` / `fofa.token` | FOFA 邮箱与 API Key |
| `fofa.all` | `true` 获取全部结果，`false` 按 `size` 截断 |
| `fofa.size` | `all: false` 时最大获取条数 |
| `fofa.batchSize` | 文件批量查询时每个查询合并的 IP 数量 |
| `fofa.timeRange` | `last_week` / `last_month` / `half_year` / `last_year` / `all` |
| `hunter.key` | Hunter API Key |
| `hunter.all` / `hunter.size` | 同上 |
| `hunter.isWeb` | Hunter `is_web` 参数（3 为全部） |
| `hunter.timeRange` | `month` / `half_year` / `year` |
| `shodan.key` | Shodan API Key（`shodandb` 使用公开的 InternetDB，无需 Key） |
| `zone.key` / `zone.size` | 0.zone API Key 与单次返回数量 |

### IP 归属地

仓库内置纯真 IP 数据库 `resource/qqwry.dat`。程序启动时依次在当前工作目录、可执行文件所在目录及其 `resource/` 子目录中查找 `qqwry.dat`；若全部缺失，则「国家 / 区域」两列为空，其余功能不受影响。更新 IP 库时直接替换该文件即可。

## 使用

```bash
# FOFA
gatherSearch fofa -d baidu.com          # 搜索域名
gatherSearch fofa -i 1.1.1.1            # 搜索 IP
gatherSearch fofa -f targets.txt        # 从文件读取域名/IP（IP 按 batchSize 合并）
gatherSearch fofa -f queries.txt -c     # 文件每行为一条自定义查询语句

# Hunter
gatherSearch hunter -d baidu.com
gatherSearch hunter -i 1.1.1.1
gatherSearch hunter -f targets.txt
gatherSearch hunter -f queries.txt -c

# Shodan（域名 DNS 信息 / 子域）
gatherSearch shodan -d baidu.com
gatherSearch shodan -f domains.txt

# Shodan InternetDB（开放端口，无需 Key）
gatherSearch shodandb -i 1.1.1.1
gatherSearch shodandb -i 192.168.1.0/24
gatherSearch shodandb -f ips.txt
gatherSearch shodandb -i 192.168.1.0/24 | httpx --title --status-code

# 0.zone
gatherSearch zone -n 某某科技             # 按企业名搜索资产
gatherSearch zone -d baidu.com           # 按域名搜索
```

> 提示：
> - IP 批量查询通过 `batchSize` 决定每条语句合并多少个 `ip="..."`；Hunter 单条语句最多 5 个拼接，注意积分消耗。
> - 结果保存在 `results/<平台>_results_<时间戳>.xlsx`，共 8 列：域名、URL、标题、IP、端口、状态码、国家、区域；终端表格输出与 XLSX 列一致。
> - 每个子命令支持 `-h/--help` 查看参数，`gatherSearch -v` 查看版本。

## 项目结构

```
gatherSearch
├── main.go                     程序入口（日志重定向到 stderr，启动 gcmd）
├── go.mod / go.sum
├── hack
│   └── config.yaml             GoFrame CLI 工程配置（gf build 交叉编译目标）
├── manifest
│   └── config/config.yaml      默认配置模板
├── resource
│   └── qqwry.dat               内置纯真 IP 库
├── internal
│   ├── cmd                     命令行定义（gcmd）：根命令与 fofa/hunter/shodan/shodandb/zone
│   ├── consts                  常量与输出列定义
│   ├── model                   配置结构、各平台 API 响应结构
│   └── service                 业务服务层
│       ├── config              配置查找与加载（gcfg）
│       ├── fofa                FOFA 搜索
│       ├── hunter              Hunter 搜索
│       ├── shodan              Shodan DNS 查询
│       ├── shodandb            Shodan InternetDB 查询
│       ├── zone                0.zone 查询
│       ├── iploc               IP 归属地查询
│       └── output              表格打印、JSONL 落盘、XLSX 导出
└── utility
    ├── httpclient              gclient 封装（超时、随机 UA、JSON 解析）
    └── qqwry                   纯真 IP 库解析
```

分层约定：`cmd` 只处理命令行参数与流程编排，业务逻辑均在 `internal/service/*`，通用能力沉淀在 `utility/*`；错误统一使用 `gerror` 包装，日志统一使用 `g.Log()`。

## 开发

```bash
go run . --help          # 直接运行
gf run main.go           # 使用 GoFrame CLI 热编译运行
go vet ./...             # 静态检查
```

## 免责声明

本项目仅面向安全研究与学习，禁止任何非法用途。使用本项目对目标进行探测前，请确认已获得合法授权；因使用本项目产生的任何直接或间接后果，均由使用者自行承担。
