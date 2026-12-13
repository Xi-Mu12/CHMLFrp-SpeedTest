# CHMLFrp-SpeedTest

<img src="./assets/CHMLFrp-SpeedTest.webp" alt="CHMLFrp-SpeedTest" width="160" />

**CHMLFrp 节点带宽与延迟测速工具**

官网：[**t.ximua.top**](https://t.ximua.top) · 下载与更新说明都在官网上

基于 Wails + Go + 原生 Web 前端构建的桌面应用：并发探测节点延迟、经 frpc 隧道实测上下行吞吐，另带节点状态、本机 IP 归属地与 Minecraft 服务器查询，Windows 版本内置自动更新。

![带宽测速界面](./assets/screenshot-bandwidth.png)

## 功能概览

- **带宽测速**：通过 frpc 隧道 + 本地回环测量真实上下行吞吐，支持多隧道并行、速率曲线、节点进度、暂停/继续/停止和结果导出。
- **延迟测速**：并发探测节点端口，通过真实 TCPing 统计平均延迟、收发次数、丢包率，并生成延迟排行榜。
- **节点筛选**：按全部、会员节点、普通节点筛选，也可以按名称或编号搜索。
- **节点状态**：查看全量节点的在线 / 离线状态、今日上传下载、带宽与 CPU 负载，以及单个节点近 7 天在线率；数据来自官方 `/node_stats` 与 `/node_uptime`，**无需登录**（也是唯一能看到离线节点的入口）。
- **节点信息**：从 CHMLFrp v2 API 获取节点名称、区域、节点组、国内/国外、建站、UDP 和防御等信息。
- **结果导出**：将节点列表和测速结果导出为 CSV 或 PNG 图片；未测速时导出的报告只包含节点清单，结果列留空。
- **本机 IP 工具**：查看本机网卡地址、当前公网 IP 的大洲、国家/省市、邮编、区号、首都、运营商、ASN、域名、时区与经纬度，并支持查询指定公网 IP。
- **MC 服务器查询**：查询 Minecraft 服务器状态。Java 版走 Server List Ping（未写端口时自动尝试 `_minecraft._tcp` SRV 记录），基岩版走 RakNet Unconnected Ping；展示 MOTD（保留颜色与格式）、版本、协议号、在线人数、延迟，Java 版还能显示服务器图标与在线玩家示例。
- **运行日志**：集中查看延迟测速和带宽测速过程中的成功、失败及警告信息；日志按天落盘并保留 7 天，可一键导出成文件。
- **账户与桌面体验**：支持可选的 OAuth2/OIDC 设备码登录、系统托盘、开机自启、关闭窗口隐藏到托盘，以及暗色/亮色/跟随系统主题。
- **自动更新**：启动后静默检查 GitHub Releases，发现新版本时展示公告，确认后后台下载并校验 SHA256，由独立的 `updater.exe` 在主程序退出后替换文件并重启；可关闭自动检查、跳过指定版本。

## 当前状态

| 模块 | 状态          | 说明 |
| --- |---------------| --- |
| 节点数据 | 可用          | 从 `https://cf-v2.uapis.cn/node` 拉取并渲染为节点卡片；节点列表免登录，节点真实 IP 需登录后经 `/nodeinfo` 获取 |
| 节点状态 | 可用          | 免登录读取 `/node_stats`（含离线节点、今日流量与负载）与 `/node_uptime`（每日在线率，最长 90 天） |
| 带宽测速 | 可用          | frpc 隧道 + 本地回环实测上下行吞吐；需登录，测速期间临时创建隧道（占用配额并消耗流量），测完立即删除；隧道数可并行 |
| 延迟测速 | 可用          | 真实 TCPing；需登录；并行探测 `7000`、`80`、`81` 端口，按丢包率和延迟排序 |
| CSV / PNG 导出 | 可用          | 通过系统保存对话框导出 |
| 本机 IP / 公网归属地 | 可用          | 本机地址由系统枚举，公网信息来自 ipwho.is（优先 IPv6，失败回落 IPv4；含大洲、首都、区号、时区、旗帜等） |
| MC 服务器查询 | 可用          | Java 版 Server List Ping（含 `_minecraft._tcp` SRV 解析）与基岩版 RakNet Ping，手写协议编解码，不依赖第三方库 |
| 运行日志 | 可用          | 按天落盘保留 7 天，可导出成文件；界面保留最近 1000 条 |
| 托盘、开机自启、主题 | 可用          | 开机自启行为随平台实现不同 |
| OAuth2/OIDC 登录 | 可用          | 内置 Public Client `client_id`，浏览器确认设备码授权，支持环境变量覆盖 |
| 自动更新 |  Windows 可用 | GitHub Releases 检查 + SHA256 校验 + 独立更新程序替换；非 Windows 仅提示前往下载 |

## 使用带宽测速

带宽测速走真实 frpc 隧道：应用在账号里为每个选中节点临时建一条 TCP 隧道，把节点上的远程端口映射回本机的回环数据源，然后经该隧道**分时打流——先测下行、再测上行，各占一半时长**（两个方向同时打会互相挤占出口带宽，单向上限会明显偏低，所以不做双向并发），测出这条通路的真实上下行吞吐。

1. 先在应用内登录 CHMLFrp 账号（隧道接口需要鉴权，未登录无法建隧道）。
2. 进入“带宽测速”，至少选择一个节点（会真实创建临时隧道、占用配额并消耗流量），再点击“开始测速”。
3. 应用会按设置的并发数处理各节点（默认 2 条隧道并行），每个节点：创建临时隧道 → 下载/复用 frpc 并按生成的配置启动 → 测量延迟 → 分时打流（先下行后上行）→ 结束后立即停止 frpc 并删除临时隧道。
4. 单个节点的结果会实时写入节点卡片，结束后可在排行榜查看并导出。

注意事项：

- 测速期间每个正在跑的节点各占 **1 个隧道配额**，同时最多占用「并行隧道数」条（默认 2），并消耗账号流量额度；节点越多、时长越长、并发越高，消耗越大。
- 各节点对隧道的**远程端口**有各自的限制（例如 #83 广州多线-2 只允许 `8002-9000`，另有节点限制 `30001-40000`、`10000-65535` 等）。应用在建隧道前会先从 `/nodeinfo` 读取该节点的 `rport`，在允许范围内选端口，范围很窄时按重试次数轮换；读不到限制才回退默认的 `20000-60000`，这种情况下个别节点可能因端口越界创建失败。
- 可在「设置 → 测速」中调整：单节点时长 5~30 秒（上下行各占一半），单方向连接数 1~8（默认 6），并行测速隧道数最少 1 条、默认 2 条，由用户填写且不超过已选节点数。不预先判断账号配额，创建隧道被服务端明确拒绝时停止并清理任务；并行任务共享本机和账号带宽。
- `frpc` 不随程序分发，首次使用会从官方下载表拉取当前平台客户端（sha256 校验）并缓存到用户缓存目录，之后直接复用；也可自行把 `frpc` 放到程序同目录（该位置的副本不做哈希校验，视为你信任的文件）。
- 下载支持断点续传：中途中断会在缓存目录留下 `.part` 文件，下次接着下，不用从头再来 14MB；缓存的客户端在复用前会用 `.sha256` 旁文件复校验，发现损坏自动删除重下。
- 打流时 frpc 会直连节点（已剔除系统代理变量），若你的网络必须经代理才能访问节点，隧道会建立失败并给出日志。

## 使用延迟测速

延迟测速需要登录：节点列表本身免登录可拉取，但每个节点的**真实 IP 要用账号令牌通过 `/nodeinfo` 获取**，拿不到 IP 就无法建立 TCP 连接。节点 IP 会在本地缓存 5 分钟（同一账号内复用），点「刷新」可强制重新拉取。

1. 启动应用并登录 CHMLFrp 账号，节点卡片会自动加载。
2. 按节点组筛选（全部 / 会员节点 / 普通节点），或用名称、编号搜索。
3. 点击节点卡片选择目标节点；不选择时默认测速当前筛选出的全部节点。
4. 点击「开始测速」，几秒后查看排行榜或导出结果。

测速参数：每个节点 TCPing 4 次、单次超时 3 秒、最大并发 20；丢包率超过 50% 的节点不计入排行榜。节点可连端口并不统一，`7000`、`80`、`81` 会并行探测，取第一个可连通者用于测速（不硬编码单一端口）。


## 下载

最新版本与三平台安装包（Windows 安装包、macOS `.dmg`、Linux `.deb`）都在官网，也可从 GitHub Releases 获取同一版本：

- 官网下载：<https://t.ximua.top>
- GitHub Releases：<https://github.com/Xi-Mu12/CHMLFrp-SpeedTest/releases/latest>

自动更新会优先从官网 <https://t.ximua.top/downloads/> 按原文件名拉取安装包（例如 `CHMLFrp-SpeedTest-windows-amd64-setup.exe`），文件未上传或校验不符时自动回退 GitHub。

> 带宽测速会临时占用账号的隧道配额并消耗流量，节点越多、时长越长，消耗越大。

## 环境要求

- Windows 10/11：需要 WebView2 Runtime。
- Go 1.25 或更高版本。
- Node.js 20 或更高版本。
- Wails CLI v2.16.0。
- Linux/macOS 构建还需要 Wails 对应的平台依赖。
- Linux 构建链接 WebKitGTK 4.1（Ubuntu 22.04+ / Debian 12+），需要 `libwebkit2gtk-4.1-dev`；4.0 在 Ubuntu 24.04 起已不再提供。
- 可选：NSIS。装了才有 `.exe` 安装包（`wails build -nsis`），没装则只产出裸 exe。
- 可选：dpkg-deb（Ubuntu/Debian 自带）。用于把 Linux 产物打成 `.deb` 安装包。
- 可选：hdiutil（macOS 自带）。用于把 macOS 产物打成 `.dmg` 安装镜像。

## 开发与构建

在项目根目录执行：

```bash
# 安装 Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@v2.16.0

# 开发模式：启动前端热更新和 Wails 桌面窗口
wails dev

# 构建生产版本，输出到 build/bin/（-clean 会先清空该目录）
wails build -clean
```

构建前请先退出正在运行的程序，否则 exe 被占用会导致写入失败。

用 VS Code 的话，仓库自带了 `.vscode/tasks.json`：`Ctrl+Shift+B` 直接跑 `wails build -clean`，也可从任务列表里选 `wails dev` 或 `go test`。

只调试前端：

```bash
cd frontend
npm install
npm run dev
```

### Linux 安装包（deb）

Linux 产物除了绿色版 zip，还可以打成 `.deb` 安装包：

```bash
# 先按上面的方式 wails build，再执行：
bash build/linux/package-deb.sh 1.48.0 amd64
# 输出 dist/CHMLFrp-SpeedTest-linux-amd64.deb
```

版本号必须符合 Debian 规则（以数字开头）；CI 发版时取 tag 去掉 `v`，手动构建记为
`0.0.0-dev`。安装后主程序位于 `/usr/bin/chmlfrp-speedtest`，并带应用列表入口与图标：

```bash
sudo apt install ./CHMLFrp-SpeedTest-linux-amd64.deb
```

deb 依赖 GTK3、WebKitGTK 4.1 与 AppIndicator，适用于 Ubuntu 22.04+ / Debian 12+。

### macOS 安装包（dmg）

macOS 同样保留绿色版 zip，并额外产出 `.dmg` 安装镜像：

```bash
# 先 wails build，再执行：
bash build/darwin/package-dmg.sh arm64
# 输出 dist/CHMLFrp-SpeedTest-darwin-arm64.dmg
```

dmg 里是 `CHMLFrp-SpeedTest.app` 和 `Applications` 快捷方式，打开后把应用拖进去即可。
应用未做代码签名与公证，首次启动需在「系统设置 → 隐私与安全性」里放行，或右键应用选择「打开」。

### 测试

```bash
# 全量单元测试：回环打流、frpc 续传与校验、节点过滤、设置项、登录态文件等
go test -tags desktop,production ./...

# 联网校验 ipwho.is 的字段映射（默认跳过，会消耗接口额度）
IPWHO_LIVE=1 go test -tags desktop,production -run TestIPWhoLive -v .

# 联网校验 Java / 基岩服务器查询（默认跳过，需要能访问外网游戏服务器）
MC_LIVE=1 go test -tags desktop,production -run TestLive -v .
```

`-tags desktop,production` 必须带上，否则 Wails 运行时缺实现，编译直接失败。

### CI

- `.github/workflows/ci.yml`：push 到 `main`/`master` 或提 PR 时自动跑 `go vet` 与 `go test`（windows-latest）。
- `.github/workflows/release.yml`：**手动触发**时三端打包；推送 `v*` tag 时额外发布到 GitHub Release（自动更新的数据源）。Linux 同时产出 zip 与 deb，macOS 同时产出 zip 与 dmg。

## 项目结构

根目录下的 Go 文件按职责分组如下（分组只是便于阅读，实际都在根目录）：

```text
.
├── main.go                  # Wails 入口：窗口配置、embed 前端产物
├── app.go                   # 绑定层：前端可调用的方法都在这里
├── version.go               # 版本号（构建时 -X main.version 注入）
│
├── 带宽测速
│   ├── bwtest.go            # 引擎：逐节点建隧道、分时打流、并行调度、清理
│   ├── bw_tunnel.go         # 隧道 API（列表 / 创建 / 删除）
│   ├── bw_frpc.go           # frpc 下载/续传/校验、配置生成与进程管理
│   ├── bw_server.go         # 本地回环数据源
│   └── bw_proc_*.go         # 各平台隐藏子进程控制台
│
├── 延迟测速
│   ├── prefer.go            # 测速流程、节点 IP 关联、排行榜事件
│   ├── ping.go              # TCPing、延迟/丢包/抖动统计
│   └── icmp_*.go            # TCPing 全超时时的 ICMP 兜底探测
│
├── 节点与账号
│   ├── nodes.go             # 节点 API、分组过滤、节点 IP 缓存
│   ├── oauth.go             # OAuth2/OIDC 设备码登录与令牌续期
│   └── auth_session*.go     # 登录态持久化（Windows 用 DPAPI 加密）
│
├── 自动更新
│   ├── update.go            # App 绑定与状态机：检查/下载/安装/取消/跳过
│   ├── internal/updater/    # GitHub Releases 查询、semver 比较、下载校验、安全解压
│   └── cmd/updater/         # 独立更新程序：等主进程退出、备份替换、失败回滚、重启
│
├── 工具与系统
│   ├── tools.go             # 本机网卡枚举与 ipwho.is 归属地查询
│   ├── mcping.go            # Minecraft Java / 基岩服务器状态查询（手写协议）
│   ├── settings.go          # 设置项读写与取值 clamp
│   ├── runlog.go            # 运行日志落盘与导出
│   ├── tray.go              # 系统托盘
│   ├── autostart_*.go       # 各平台开机自启
│   └── icon_*.go            # 各平台托盘图标资源
│
├── *_test.go                # 单元测试：回环打流、frpc、节点、设置、登录态、MC 查询、更新
├── frontend/                # 原生 HTML/CSS/JavaScript 前端
├── assets/                  # 应用展示资源（logo、界面截图）
├── build/                   # Wails 图标、平台配置与安装包打包脚本（deb / dmg）
└── docs/                    # GitHub Pages 站点根：首页、隐私政策与服务条款
```

## 外部服务

- [CHMLFrp v2 API](https://cf-v2.uapis.cn)：获取节点列表；带宽测速时创建/删除临时隧道。
- [frpc 下载表](https://cf-v1.uapis.cn/download/frpc/frpc_info.json)：按平台拉取 frpc 客户端，不随程序分发；下载后按表中的 sha256 校验，支持断点续传，复用前用 `.sha256` 旁文件复校验。
- [ipwho.is](https://ipwho.is)：查询公网 IP 的地理位置、运营商、ASN、时区与旗帜；免密钥，1000 次/天。
- [GitHub Releases](https://github.com/Xi-Mu12/CHMLFrp-SpeedTest/releases)：自动更新源，公开仓库匿名访问，客户端不含任何 Token；只用 `releases/latest`，自动排除 Draft 与 Pre-release。
- QZhua OIDC 服务：仅在配置 `QZHUA_CLIENT_ID` 后用于账户登录。

## 贡献

欢迎提交 Issue 和 Pull Request！

### Pull Request 要求

- 当 `git commit` 时请遵循 **Conventional Commits** 规范

## 法律与隐私

- [官网主页](https://t.ximua.top)
- [隐私政策](https://xi-mu12.github.io/CHMLFrp-SpeedTest/privacy.html)
- [服务条款](https://xi-mu12.github.io/CHMLFrp-SpeedTest/terms.html)

## 许可证

[MIT License](./LICENSE)

## 作者

XiMu · [ximu.setback@qq.com](mailto:ximu.setback@qq.com)
