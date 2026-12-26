# Jeemi

Jeemi 是面向 Windows、macOS 和 Linux 的桌面代理管理客户端，使用 Wails、Go 和 React 构建，通过独立运行的官方 mihomo 核心提供代理能力。

Jeemi 负责管理订阅、本地配置、脚本、核心版本与系统网络设置。项目不提供代理节点或订阅服务，使用独立的官方 mihomo 可执行文件。首次安装推荐下载完整包，之后仍可在客户端单独下载或导入核心。

策略组与规则集支持搜索、关联筛选、启用开关和带引用保护的批量删除，卡片图标独立显示；订阅与资源编辑器共用 150 项可搜索、多列展开的 Emoji 图标。新建进程模板只创建和绑定当前平台的进程资源。

## 官方信息

- [Jeemi官方交流群](https://t.me/Jeemi_group)：反馈问题 / 交流使用。
- [Jeemi官方频道](https://t.me/Jeemi_channel)：官方更新公告。

## 主要功能

- 导入和更新订阅，支持 URL、文件和二维码，显示订阅流量及有效期信息。URL 订阅可设置每10分钟、30分钟、1小时、3小时或12小时自动更新，默认1小时，只自动更新当前选中的 URL 订阅；隐藏到托盘仍继续，失败保留旧修订，其它订阅可手动刷新。
- 在配置页管理链式代理：手动组批量导入 URI/YAML，订阅组从 URL 筛选和刷新落地节点；关联分组后按选择器和中继名称生成链路。
- 使用可视化本地配置或隔离 JavaScript 脚本重构订阅；每份订阅选择其中一种处理方式。
- 管理可复用的本地策略组、选择器和规则集，支持排序、启用开关、节点名称与协议筛选。
- 内置常规通用、进程规则两套本地可编辑配置。🚀 Jeemi、🤖 AI+Google、✈️ IM、🎬 Video 各带 Auto，AI+Google 主组和 Auto 均排除 HK；Instagram 独立归 Video，IM 包含 Telegram、Discord、WhatsApp、LINE；进程规则按平台生成，浏览器条目直接写入对应进程规则集。规则集与策略组卡片可整体开关。规则离线保存，支持可视化增删改与 YAML 编辑，无仓库更新。通用方案 inline 展开 CN 直连规则，使用已安装的本地 GeoSite/GeoIP；进程方案的路由规则不引用 GEO，国内常用应用与指定浏览器直连（Windows Edge、Ubuntu/Linux Firefox、macOS Chrome），需要可用的进程查询。macOS 匹配 Chrome 主进程及完整 `Google Chrome.app` 应用包目录，不为 Safari 或共享 WebKit 进程添加直连规则，不查询或修改默认浏览器设置。两套方案均让专用站点优先、漏网走 Jeemi。主页 Fake IP 过滤默认包含 96 项，其中 geosite:private 和 geosite:cn 仍需要 GeoSite 库，进程方案也一样；已有过滤列表不被新默认值覆盖。
- 本地配置和脚本支持 JSON 导入导出；配置包包含关联策略组和规则集。
- 保存或关联前验证候选配置，失败时保留旧配置并允许继续编辑；运行配置更新失败时保留上一份可用状态。
- 配置按结构版本隔离，首次复制到新工作区并保留原配置供旧版使用；未知可选字段兼容保留，迁移失败不覆盖原配置。旧目录与新工作区后续编辑独立，不自动合并。
- 启动时检查订阅记录和必要配置；损坏文件按确认流程恢复，保留来源和缓存原文；未来格式或必需功能不支持时保留文件，不提供删除修复。
- 管理 mihomo 版本和 GEO 数据，配置系统代理、TUN、DNS、端口和局域网访问。主页只提醒当前配置实际引用的 GEO 库缺失或异常，未使用 GEO 时无需安装。
- 查看实时流量、连接、日志和节点延迟；提供浅色/深色主题和中英文界面。
- 按订阅记住手动选择器和全局模式的节点选择，代理或客户端重启后恢复仍有效的选择。

## 界面预览

| 主页 · 浅色主题                                            | 主页 · 深色主题                                           |
| ---------------------------------------------------------- | --------------------------------------------------------- |
| ![Jeemi 主页，浅色主题](assets/screenshots/home-light.png) | ![Jeemi 主页，深色主题](assets/screenshots/home-dark.png) |

| 订阅与代理选择器                                                     | DNS 配置                                                     |
| -------------------------------------------------------------------- | ------------------------------------------------------------ |
| ![Jeemi 订阅与代理选择器](assets/screenshots/subscriptions-dark.png) | ![Jeemi DNS 配置](assets/screenshots/dns-settings-light.png) |

| 工具 · DNS查询                                                     | 实时链接                                                     |
| -------------------------------------------------------------------- | ------------------------------------------------------------ |
| ![Jeemi DNS查询](assets/screenshots/tools-dns-query.png) | ![Jeemi DNS 配置](assets/screenshots/net-status.png) |

## 下载与使用

打开 [最新版本](https://github.com/bluevava/jeemi-desktop/releases/latest)，在发布说明的下载表中按平台与 CPU 架构选择对应按钮；旧版本见 [历史版本](https://github.com/bluevava/jeemi-desktop/releases)。Windows/macOS 提供 ZIP，Linux 提供 tar.gz，各有 x64（amd64）和 ARM64 两种架构。Intel / AMD 64 位电脑选择 x64，Apple Silicon Mac 选择 ARM64。

发布版本由本仓库的 [GitHub Actions 构建发布工作流](https://github.com/bluevava/jeemi-desktop/actions/workflows/release.yml)自动编译、打包并发布到 Releases。六个目标的测试、构建与产物校验全部通过后才公开发布；可在工作流页面查看对应版本的构建记录。

**首次安装请选择第一张表里的完整包（文件名带 `-Full`）**。完整解压后再启动。Windows/Linux 请一同保留 `Jeemi`、`jeemi-authorizer` 和 `JeemiOffline/`，Windows 程序带 `.exe` 后缀。macOS 请复制整个 `Jeemi.app`。

全新数据目录会从包内安装并选中发布时最新稳定版 mihomo，同时安装 GeoIP（MMDB）、GeoSite 和 ASN。这一步不需要访问 GitHub。你仍需提供自己的订阅并按系统提示授权。没有可用代理时，可先导入本地订阅文件。远程订阅、远程规则、可选外部 UI 和系统运行库可能需要另外联网获取。

已有设置、核心或 GEO 数据时跳过整套安装，保留当前选择、修订和更新源。**客户端自动更新只下载精简包**。程序和数据分开保存，数据位于系统用户目录的 `jeemi_data`。

完整包使用 [V2Fly 的 GeoSite](https://github.com/v2fly/domain-list-community)（MIT）以及 [DB-IP Country Lite](https://db-ip.com/db/download/ip-to-country-lite) 和 [ASN Lite](https://db-ip.com/db/download/ip-to-asn-lite)（[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)）。数据覆盖与设置页的在线推荐源有差异。需要 GeoIP DAT 或特定分类时可在主页设置中另行更新或导入。版本、摘要、许可和对应源码链接见包内 `JeemiOffline/`。

Linux 当前系统代理适配 Ubuntu/GNOME。公开二进制使用 Ubuntu 22.04 和 WebKitGTK 4.1 构建，目标系统需要对应运行库；其他桌面环境的系统代理及全部发行版兼容性尚未保证。Windows 发布包目前没有 Authenticode 签名或安装器。

### Windows 网络诊断

代理启动后，点击主页运行状态下的 **网络诊断**。启动检查只访问本机。**检测联网** 会测试本地 DNS 和到 `www.gstatic.com` 的 HTTPS 连接。**修复并复检** 还会刷新系统代理通知和 DNS 缓存。检测结果仅代表测试地址。

TUN 模式下，如果 Windows 手动代理指向已停止的单一本机端口，Jeemi 会在确认自动路由、混合端口和代理设置满足条件后，临时接管这个端口对应的流量。停止后恢复原设置，保留运行期间做出的新修改。PAC 脚本、远程代理和网卡 DNS 设置保持不变。升级后请按提示更新 Windows 授权助手。

### Windows 字体建议

区域 / 国旗图标使用随客户端内置的 SVG，无需额外安装国旗字体。

1. 打开上面的下载页面，下载 Emoji 字体文件。
2. 双击下载的字体文件，打开字体预览窗口。
3. 点击 **“安装”**，完成字体安装。
4. 通过系统托盘菜单退出 Jeemi，再重新启动客户端，使新字体生效。

### Linux 首次运行

1. 下载匹配 CPU 架构的 Linux 发布包并解压，保留同目录中的 `Jeemi` 和 `jeemi-authorizer`。
2. 右键 **Jeemi** 可执行程序，打开 **“属性”**，在权限设置中开启 **“作为程序执行(E)”** 开关。
3. 关闭属性窗口，再次右键 **Jeemi**，选择 **“运行”**。

不同文件管理器的入口和文字可能略有不同，例如显示为“允许作为程序执行文件”。启动后按客户端提示完成代理授权即可。

### macOS 首次打开

macOS 下载包使用 **ad-hoc 签名，未经 Apple 公证**，首次打开可能被系统阻止。下载本仓库 Releases 中的 macOS ZIP 后，按以下步骤打开：

1. 双击下载的 `.zip` 文件，系统会自动解压；如果浏览器已经自动解压，直接使用解压后的目录。
2. 进入解压后的目录，双击 **Jeemi**（`Jeemi.app`）。
3. 如果提示无法验证开发者或 Apple 无法检查应用的安全性，点击 **“完成”或“已完成”**，**不要点击“移到废纸篓”**。
4. 打开 **系统设置 → 隐私与安全性**，向下滚动到 **“安全性”**，在应用来源设置附近找到 Jeemi 被阻止打开的提示。
5. 点击 Jeemi 对应的 **“仍要打开”**（部分系统显示为“仍然打开”）。
6. 按系统提示输入密码授权，并在再次出现的确认窗口中点击 **“打开”**，即可运行 Jeemi。

完成后，通常可以直接双击 Jeemi 打开。系统界面和按钮文字可能随 macOS 版本变化，参见 [Apple 官方打开说明](https://support.apple.com/zh-cn/102445)。首次安装或更新代理授权助手时，客户端还会请求管理员授权；签名与构建说明见 [BUILDING.md](BUILDING.md)。

## 订阅格式

URL 订阅支持仅含 `proxy-providers` 的原生配置。名称留空时，Jeemi 会依次尝试服务端标题、订阅信息中的名称、响应头中的文件名和网址主机名。刷新时仅更新服务端提供的有效流量与到期信息，自动更新间隔沿用你的选择。遇到登录页或错误响应，保留上次有效订阅。

订阅卡片标题右侧提供复制、刷新和更多操作，流量与时间信息下方显示脚本、配置、链式三行绑定状态。未绑定时点击“绑定”，已绑定时可点击名称更换或直接“解绑”；脚本与配置互斥。复制按钮对 URL/二维码复制完整订阅 URL，对文件复制客户端保存的当前原文路径。

订阅默认按添加顺序排列，新订阅排在最后，刷新或编辑不会改变位置。拖动卡片左下角手柄可调整顺序，也可聚焦手柄后使用方向键；手动顺序自动保存并在重启后恢复。

链式代理位于配置页面的独立标签。先创建手动组或订阅组并添加落地节点，再在订阅卡片“链式”行点击“绑定”选择分组。可同时绑定多个组，“解绑”移除全部关联。目标选择器筛选留空时只加入最终 MATCH 对应的选择器；中继和落地的名称条件支持 `|` 或、`&` 与、`!` 排除。当前只匹配选择器直接引用的顶层节点及 include-all 顶层节点，不展开嵌套组或远程提供者。生成节点追加到原选择器，使用时需选中对应链式节点；原节点仍保留。

**优先推荐 mihomo 原生 YAML 订阅结构**，便于完整表达节点、DNS、策略组和规则。具体字段与写法请参考 [mihomo 官方配置文档](https://wiki.metacubex.one/config/)。Jeemi 也支持相同配置结构的 JSON；最终运行配置还会应用客户端中的本地配置或脚本及主页设置。

文件订阅支持手动刷新：导入时记住本地来源路径，刷新时重新读取并校验，失败保留旧修订。文件移动或删除后，可在编辑订阅时重新选择文件，保存后生效。之前未记录来源路径的文件订阅需要重新选择一次；文件不自动更新，Jeemi 不改写或删除原始文件。

生成运行配置时会静默过滤已知不受支持的节点协议与 Snell v6 等不兼容节点，清理其引用，订阅原文完整保留。过滤后为空的选择器使用 `REJECT`；其余配置错误仍需修正。远程节点提供者的内容继续由 mihomo 处理。

需要使用通用 URI 订阅时，推荐按 [通用 URI 订阅结构解析说明文档](URI_SUBSCRIPTION.md) 将 **mihomo 节点协议作为 URI scheme、标准字段名作为查询参数名**，数组和对象使用 URL 编码后的 JSON。文档包含协议目录、字段、编码规则和完整示例，支持明文列表或整份列表的单层 Base64 编码。无法识别或字段错误的 URI 节点按行跳过，有效节点继续解析；没有可用节点或公共 DNS/证书元数据错误时保留旧订阅。

**Jeemi 的通用 URI 订阅支持自定义节点 DNS**：通过 `host://域名?server=...` 为代理节点的服务器域名指定解析器，支持 IP、DoH 等地址，具体写法见 [自定义节点 DNS](URI_SUBSCRIPTION.md#node-dns)。

其他客户端的部分 URI 参数别名、旧式 SS 链接、VMess JSON/SSR Base64 以及 Surge 配置也提供兼容解析，但不推荐作为新订阅的输出格式。兼容范围以说明文档和当前实现为准，不代表完整支持其他客户端的所有路由或私有字段。普通订阅和链式代理共用解析器，实际协议能力仍取决于所选 mihomo 核心。

## 项目结构

```text
client/
├── main.go                 资源嵌入与启动入口
├── go.mod / go.sum         Go 依赖
├── wails.json              应用信息与版本
├── frontend/               React、TypeScript 与界面资源
├── internal/
│   ├── desktop/            Wails 桥接和窗口生命周期
│   ├── application/        业务用例和运行配置协调
│   ├── config/             配置解析、组合与校验
│   ├── profile/            本地配置持久化
│   ├── subscription/       订阅获取与持久化
│   ├── subscriptionformat/ 订阅格式识别与转换
│   ├── localscript/        本地脚本存储与执行
│   ├── mihomo/             核心进程与控制会话
│   └── platform/           系统网络、授权助手和平台适配
├── cmd/                    授权助手与 Windows 资源工具
├── build/                  图标、清单与打包资源
└── tools/                  独立前端构建、平台打包和产物验证
.github/workflows/          源码检查与版本发布
```

`client/` 是唯一 Go 模块，模块名为 `jeemi`。前端通过窄接口调用 Go；系统代理、进程与权限操作在 Go 层执行。

## 开发与构建

需要 Go、Node.js、pnpm、Wails CLI 和对应平台原生开发库。版本分别由 `client/go.mod`、`client/.node-version` 和 `client/frontend/package.json` 声明。

```sh
pnpm --dir client/frontend install --frozen-lockfile
cd client
wails dev
```

Linux 开发需要追加 `-tags webkit2_41`。完整环境准备、macOS 开发标签、测试命令、平台构建与发布包内容见 [BUILDING.md](BUILDING.md)。产品版本以 `client/wails.json` 的 `info.productVersion` 为准，版本变更见 [CHANGELOG.md](CHANGELOG.md)。

## 参与贡献

欢迎提交问题和 Pull Request。请说明系统、CPU 架构、Jeemi/mihomo 版本、复现步骤与预期行为；分享日志或配置时移除订阅地址中的令牌、节点凭据和控制密钥。

普通测试使用临时数据和假后端，不应改变实际系统代理、DNS、路由或授权状态。平台网络功能的实机验收请单独说明。

## 致谢

- [MetaCubeX/meta-rules-dat](https://github.com/MetaCubeX/meta-rules-dat)：内置离线规则基线；固定版本、摘要及 GPL-3.0 许可证见 [规则资源声明](client/internal/config/presets/data/README.md)。

- [Wails](https://github.com/wailsapp/wails)：应用框架。
- [Mihomo](https://github.com/MetaCubeX/mihomo)：代理核心。
- [flag-icons](https://github.com/lipis/flag-icons) 与 [Twemoji](https://github.com/jdecked/twemoji)：内置国家及地区 SVG 旗帜，无需安装国旗字体；来源、修改说明和许可证见 [资源声明](client/frontend/public/flags/README.md)。
- [FlClash](https://github.com/chen08209/FlClash)：参考项目。
- [Jeeyio](https://t.me/jeeyio_channel)：赞助支持。

## 许可证

Copyright © 2026 bluevava and contributors.

Jeemi 按 GNU General Public License version 3（GPL-3.0-only）发布，详见 [LICENSE](LICENSE)。依赖库及官方 mihomo 各自保留其版权和许可证，Jeemi 的许可证不替代这些声明。
