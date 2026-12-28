# gatherSearch

基于 [GoFrame v2](https://goframe.org) 重构的多平台资产信息收集命令行工具。集成 FOFA、Hunter、Shodan、Shodan InternetDB、0.zone 等搜索引擎，支持单目标与批量查询，结果实时落盘并导出为 XLSX，同时内置纯真 IP 库输出归属地与区域。

> 仅面向安全研究与授权测试，详见文末免责声明。

## 功能特性

- 五个子命令：`fofa`、`hunter`、`shodan`、`shodandb`、`zone`
- 支持域名 / IP / CIDR / 批量文件（自动区分 IP 与域名，`shodandb` 文件同样支持 CIDR）/ 自定义语法（`-c`）
- FOFA、Hunter、Shodan DNS、0.zone 均支持自动翻页；FOFA、Hunter 内置限流与有限次重试
- FOFA 支持按 `timeRange` 自动追加时间过滤；Hunter 自动携带起止时间
- Shodan DNS 仅输出 `A` 记录并按 `more` 翻页；Shodan 请求失败不会泄露 API Key（日志与错误信息均脱敏）
- 查询前校验平台 Key 与 API 地址，使用默认模板占位符或非法 URL 会直接报错退出（退出码非 0）
- 查询过程实时写入 JSONL，结束后自动转为 XLSX 并删除中间文件；无结果时不生成空文件
- 支持离线 IP 归属地：从可执行文件同目录加载 `qqwry.dat` 输出「国家 / 区域」两列，缺失时提示并跳过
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

配置文件固定为可执行文件同目录的 `config.yaml`。程序每次启动都会检查该文件，不存在时自动在同目录生成一份默认 `config.yaml`（无参数启动也会生成），不会读取工作目录或 `manifest/config/` 下的配置。

配置项说明（均位于 `module` 下）：

| 配置项 | 说明 |
| --- | --- |
| `fofa.token` | FOFA API Key |
| `fofa.all` | `true` 获取全部结果，`false` 按 `size` 截断 |
| `fofa.size` | `all: false` 时最大获取条数 |
| `fofa.batchSize` | 文件批量查询时每个查询合并的 IP 数量 |
| `fofa.timeRange` | `last_week` / `last_month` / `half_year` / `last_year` / `all` |
| `hunter.key` | Hunter API Key |
| `hunter.all` / `hunter.size` | 同上 |
| `hunter.isWeb` | Hunter `is_web` 参数（3 为全部） |
| `hunter.timeRange` | `month` / `half_year` / `year` |
| `shodan.key` | Shodan API Key（`shodandb` 使用公开的 InternetDB，无需 Key）；IP 查询走 `/shodan/host/{ip}`，会消耗 Shodan 查询额度 |
| `zone.key` / `zone.size` | 0.zone API Key 与单页数量（接口上限 100，超出按 100 请求；程序按 `total` 自动翻页） |

> 占位符 Key（如 `your-fofa-token`）、空 Key 或非法的 `url` 会在发起请求前被拦截并提示；`shodandb` 使用公开接口，不读取配置也不要求 Key。

### IP 归属地

程序启动子命令时仅检查可执行文件同目录下的 `qqwry.dat`（每次运行只检查并提示一次）：

- 同目录存在 `qqwry.dat`：加载并输出「国家 / 区域」两列
- 同目录不存在：日志提示未找到文件并给出下载地址，「国家 / 区域」两列为空，其余功能不受影响

项目根目录已放置最新的 `qqwry.dat`，构建或部署时需将其复制到可执行文件同目录。纯真官方已于 2024-10 停止发布 dat 格式，目前可从社区每日自动同步镜像更新：<https://github.com/FW27623/qqwry>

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

# Shodan（域名查 DNS A 记录；IP/CIDR 查主机端口与服务详情）
gatherSearch shodan -d baidu.com
gatherSearch shodan -i 1.1.1.1
gatherSearch shodan -i 192.168.1.0/24
gatherSearch shodan -f targets.txt      # 每行可为域名、IP 或 CIDR

# Shodan InternetDB（开放端口，无需 Key；文件每行可写 IP 或 CIDR）
gatherSearch shodandb -i 1.1.1.1
gatherSearch shodandb -i 192.168.1.0/24
gatherSearch shodandb -f ips.txt
gatherSearch shodandb -i 192.168.1.0/24 | httpx --title --status-code

# 0.zone（按返回总数自动翻页）
gatherSearch zone -n 某某科技             # 按企业名搜索资产
gatherSearch zone -d baidu.com           # 按域名搜索
```

> 提示：
> - CIDR 展开规则：`/31`、`/32`（IPv6 为 `/127`、`/128`）保留全部地址；其余网段去掉网络地址与广播地址，仅查询主机地址。
> - IP 批量查询通过 `batchSize` 决定每条语句合并多少个 `ip="..."`；Hunter 单条语句最多 5 个拼接，注意积分消耗。
> - 结果保存在 `results/<平台>_results_<时间戳>.xlsx`，共 8 列：域名、URL、标题、IP、端口、状态码、国家、区域；终端表格输出与 XLSX 列一致。无结果时不生成 XLSX。
> - 命令失败时退出码非 0，可直接用于脚本判断；每个子命令支持 `-h/--help` 查看参数，`gatherSearch -v` 查看版本。
> - 单个 HTTP 请求超时时间为 20 秒（覆盖连接、等待响应与读取响应体）。
> - 请求节流：同一主机两次请求最小间隔 1 秒（并发调用同样按间隔排队）；FOFA/Hunter 翻页间隔 3 秒、Shodan/0.zone 翻页间隔 1 秒、ShodanDB 每个 IP 间隔 3 秒；收到 HTTP 429/503 时按 `Retry-After` 冷却（缺省 10 秒，上限 120 秒）。
> - 发布时请将项目根目录的 `qqwry.dat` 与可执行文件放在同一目录，否则不输出国家/区域。

## 项目结构

```
gatherSearch
├── main.go                     程序入口（日志重定向到 stderr，启动 gcmd）
├── go.mod / go.sum
├── hack
│   └── config.yaml             GoFrame CLI 工程配置（gf build 交叉编译目标）
├── manifest
│   └── config/config.yaml      默认配置模板（仅作参考，程序不读取）
├── qqwry.dat                   纯真 IP 库（运行时需复制到可执行文件同目录）
├── internal
│   ├── cmd                     命令行定义（gcmd）：根命令与 fofa/hunter/shodan/shodandb/zone
│   ├── consts                  常量与输出列定义
│   ├── model                   配置结构、各平台 API 响应结构
│   └── service                 业务服务层
│       ├── config              配置查找与加载（gcfg）
│       ├── fofa                FOFA 搜索
│       ├── hunter              Hunter 搜索
│       ├── shodan              Shodan 查询（域名 DNS / IP 主机信息）
│       ├── shodandb            Shodan InternetDB 查询
│       ├── zone                0.zone 查询
│       ├── iploc               IP 归属地查询
│       └── output              表格打印、JSONL 落盘、XLSX 导出
└── utility
    ├── httpclient              gclient 封装（超时、随机 UA、JSON 解析、按主机限速）
    └── qqwry                   纯真 IP 库解析
```

分层约定：`cmd` 只处理命令行参数与流程编排，业务逻辑均在 `internal/service/*`，通用能力沉淀在 `utility/*`；错误统一使用 `gerror` 包装，日志统一使用 `g.Log()`。

## 开发

```bash
go run . --help          # 直接运行
gf run main.go           # 使用 GoFrame CLI 热编译运行
go vet ./...             # 静态检查
go test ./...            # 单元测试与本地 stub 回归测试
```

## 免责声明

本项目仅面向安全研究与学习，禁止任何非法用途。使用本项目对目标进行探测前，请确认已获得合法授权；因使用本项目产生的任何直接或间接后果，均由使用者自行承担。
