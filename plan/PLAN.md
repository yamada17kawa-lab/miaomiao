# naraigo 开发计划

> 最后更新：2026-12-15

## 一、项目目标

做一个**跨平台的桌面代理客户端**：输入机场订阅链接或本地配置文件，解析节点、生成 mihomo 配置、启动内核，并通过 Wails 界面管理节点和查看状态。

**核心分工**：自己的 Go 代码负责"下载、解析、组装、调度"；mihomo 内核负责"真正转发流量"。

```mermaid
flowchart LR
    A["订阅链接 / 本地 YAML"] --> B["subscription 下载"]
    B --> C["parser 解析"]
    C --> D["builder 组装"]
    D --> E["config.yaml"]
    E --> F["core 启动 mihomo"]
    F --> G["mihomo 转发流量"]
    H["Wails 界面"] --> B & D & F
    H <--> I["mihomo REST API :9090"]
```

---

## 二、技术选型

| 部分 | 选型 | 说明 |
|---|---|---|
| 语言 | Go 1.26（以 go.mod 为准） | 学习目标 |
| GUI | Wails v3 | 目前为 alpha，**锁定版本号**；若遇到坑多可退回 Wails v2 |
| 代理内核 | mihomo 子进程 | 不嵌入，隔离清晰；注意 mihomo 为 GPL-3.0，打包分发时遵守许可证 |
| YAML 解析 | `gopkg.in/yaml.v3` | 已跑通 |
| 版本控制 | Git + SSH | 远程仓库 `yamada17kawa-lab/miaomiao` |

---

## 三、目录结构（最终形态）

```
naraigo/
├── main.go                  # Wails 入口，注册服务
├── app.go                   # 暴露给前端的服务方法
├── internal/                # 纯逻辑，不 import Wails，可单测
│   ├── subscription/
│   │   └── fetch.go         # 下载订阅、读取流量信息
│   ├── parser/
│   │   ├── parser.go        # 对外入口 Parse()
│   │   ├── config.go        # Config / DNS
│   │   ├── node.go          # Node（强类型字段 + Raw 原始字段）
│   │   ├── group.go         # ProxyGroup
│   │   ├── rule.go          # Rule + UnmarshalYAML
│   │   └── link/            # 阶段 4：ss:// vmess:// trojan:// 解析
│   ├── builder/
│   │   └── builder.go       # BuildConfig(...) → YAML
│   └── core/
│       ├── process.go       # 启动/停止 mihomo，读日志
│       └── api.go           # 调用 mihomo REST API
├── templates/               # 配置模板
├── plan/                    # 计划文档
├── frontend/                # Wails 前端
├── go.mod / go.sum
└── .gitignore
```

---

## 四、分阶段计划

### 阶段 0：环境与仓库 ✅
- [x] Go 环境、GOPATH、GOPROXY
- [x] Git + SSH 打通，代码已推送

### 阶段 1：解析层（进行中）
**目标**：把一份 Clash YAML 完整解析成 `Config` 结构体，且不丢失节点字段。

- [x] `Config` / `DNS` 结构体（`map[string]string` 处理 hosts 和 nameserver-policy）
- [x] `Node` 基础结构体
- [ ] `Node` 增加 `Raw map[string]any`（`yaml:"-"`），自定义 `UnmarshalYAML` 同时填充强类型字段和 Raw，**避免 ws-opts / sni / plugin 等字段丢失**
- [ ] `ProxyGroup` 结构体（含 `url`、`interval`，供 url-test / fallback 使用）
- [ ] `Rule` + `UnmarshalYAML`：处理 2 段（`MATCH,目标`）、3 段、4 段（`no-resolve` 等，存入 `Params []string`）
- [ ] 字段命名统一：`Proxies []Node`、`ProxyGroups []ProxyGroup`（tag `proxy-groups`）、`Rules []Rule`、`Dns` → `DNS`
- [ ] `parser.go`：`Parse(data []byte) (*Config, error)`，错误用 `fmt.Errorf("...: %w", err)` 包装
- [ ] `parser_test.go`：解析 `file/yaml/iKuuu_V2.yaml` 的集成测试 + `Rule` 表驱动测试
- [ ] `go mod tidy`（修正 yaml 依赖的 `// indirect` 标记）

**验收**：`go test ./...` 通过；`go run .` 能打印 `cfg.Port`、`cfg.DNS.Nameserver[0]`、`cfg.Proxies[0].Name`、节点数 / 策略组数 / 规则数。

### 阶段 2：内核层（Core）⭐ 第一个端到端里程碑
**目标**：先直接把现有 YAML 交给 mihomo，跑通"能上网"。

- [ ] 下载 `mihomo.exe` 放到 `bin/`（加入 `.gitignore`）
- [ ] `os/exec` 启动子进程，`-d <数据目录> -f <配置文件>`
- [ ] 同时读取 **stdout 和 stderr**（`bufio.Scanner`），日志打印到控制台
- [ ] 启动前检测 7890 / 9090 端口是否被占用，防止残留进程
- [ ] 停止：Windows 不能给子进程发 SIGINT，使用 `cmd.Process.Kill()`；`os/signal` 只用于捕获自身退出并清理子进程
- [ ] 首次运行的 GeoIP / GeoSite 下载：提示用户或预置文件
- [ ] `core/api.go`：调用 `127.0.0.1:9090`（配置 `secret`），实现获取节点列表、测延迟、切换节点

**验收**：程序启动 mihomo 后，`curl -x http://127.0.0.1:7890 https://www.google.com` 返回内容；程序退出后 mihomo 进程也随之退出。

### 阶段 3：订阅下载 + 组装层（Builder）
- [ ] `subscription/fetch.go`：`net/http` 下载，设置 `User-Agent: clash.meta`、超时
- [ ] 解析响应头 `subscription-userinfo`（已用流量、总量、到期时间）
- [ ] `builder.go`：基于模板生成 `proxies`（使用 Node.Raw 原样输出）、`proxy-groups`、`rules`
- [ ] `yaml.Marshal` 输出，用 `mihomo -t -d <目录> -f config.yaml` 校验
- [ ] Builder 单元测试：生成结果再 Parse 回来，字段不丢失

**验收**：输入订阅链接 → 生成 config.yaml → mihomo `-t` 校验通过 → 阶段 2 的启动流程可用。

### 阶段 4：多协议链接解析（Base64 订阅）
- [ ] Base64 订阅解码（兼容标准 / URL-safe、有无 padding）
- [ ] 接口 `LinkParser` + `map[string]LinkParser` 注册表（按 scheme 分发）
- [ ] 实现 `ss://`、`vmess://`、`trojan://`，输出统一的 `Node`（含 Raw）
- [ ] 坏行跳过 + 错误汇总（`errors.Join`）
- [ ] 每种协议的表驱动测试

### 阶段 5：Wails 界面
- [ ] `wails3 init` 最小项目跑通（锁定版本）
- [ ] `app.go` 暴露：`ImportSubscription`、`ImportFile`、`StartCore`、`StopCore`、`ListProxies`、`SelectProxy`、`TestDelay`
- [ ] 前端：订阅输入框 + 节点列表（延迟）+ 启动/停止按钮 + 日志区（事件实时推送）+ 流量 / 到期信息
- [ ] Vanilla JS 或 Svelte

### 阶段 6：桌面体验（迭代）
- [ ] 系统托盘
- [ ] 订阅持久化与定时更新
- [ ] 配置热重载（调用 mihomo `PUT /configs`）
- [ ] 系统代理开关（Windows 注册表 / macOS networksetup）
- [ ] 开机自启

---

## 五、学习原则

1. **每次只攻一个点**：解析 → 内核 → 组装 → 界面，按顺序推进。
2. **纯逻辑放 `internal/`**：不 import Wails，方便单测。
3. **错误处理**：用 `fmt.Errorf("...: %w", err)` 包装，用 `errors.Is` / `errors.As` 判断。
4. **结构体字段大写 + `yaml` tag**，缩写全大写（`DNS`、`URL`、`ID`）。
5. **每个阶段**：`gofmt` + `go vet` + `go test ./...` 通过后再提交 git。
6. **不确定就画图**：控制流、数据流向，画出来就懂了。

## 六、参考资料

| 资源 | 用途 |
|---|---|
| [Go 官方 Tour（中文）](https://tour.go-zh.org) | 基础语法 |
| [Go by Example](https://gobyexample.com) | 按主题查用法 |
| [mihomo 文档](https://wiki.metacubex.one) | 配置格式、API |
| [mihomo 源码](https://github.com/MetaCubeX/mihomo) | 参考实现 |
| [Wails 文档](https://v3alpha.wails.io) | GUI 框架 |
