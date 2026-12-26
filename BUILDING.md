# 开发、构建与发布

本文的命令从公开仓库根目录执行。`client/` 是 Wails 工程和唯一 Go 模块。

## 工具版本

| 工具    | 版本来源                                                   |
| ------- | ---------------------------------------------------------- |
| Go      | `client/go.mod` 的 toolchain 或 go 声明                    |
| Wails   | `client/go.mod` 锁定的 `github.com/wailsapp/wails/v2` 版本 |
| Node.js | `client/.node-version`                                     |
| pnpm    | `client/frontend/package.json` 的 packageManager           |

安装对应版本的 Go 和 Node.js 后，可读取工具信息：

```sh
node client/tools/release.mjs metadata
```

按输出版本安装 pnpm 和 Wails CLI。例如，当前版本可执行：

```sh
npm install --global pnpm@11.5.0
go install github.com/wailsapp/wails/v2/cmd/wails@v2.14.0
pnpm --dir client/frontend install --frozen-lockfile
```

将 Go 的 `bin` 目录加入 PATH。Windows 需要 WebView2 Runtime；macOS 构建需要 Xcode Command Line Tools，当前 Node.js 工具链要求 macOS 13.5 或更新系统。完整依赖参见 [Wails 安装说明](https://wails.io/docs/gettingstarted/installation/)。

Ubuntu 22.04 的原生依赖：

```sh
sudo apt-get update
sudo apt-get install -y build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev binutils
```

Linux 发布使用 WebKitGTK 4.1。运行环境需要 `libgtk-3-0` 与 `libwebkit2gtk-4.1-0` 等对应运行库；构建清单会记录实际系统与 ELF 依赖，不能只根据 glibc 版本判断兼容性。

## 开发运行与检查

```sh
cd client
wails dev
```

Linux 使用 `wails dev -tags webkit2_41`。macOS 无证书开发使用 `wails dev -tags jeemi_local_test`；需要代理授权时，先用下方完整构建入口生成带助手的应用包。

以下命令从仓库根执行：

```sh
pnpm --dir client/frontend typecheck
pnpm --dir client/frontend test --maxWorkers=2
node --test client/tools/*.test.mjs
go -C client test ./...
go -C client vet ./...
```

Linux 的 Go 命令添加 `-tags webkit2_41`，如 `go -C client test -tags webkit2_41 ./...`。macOS 公开构建使用 `jeemi_local_test`，验证该配置时相应添加 `-tags jeemi_local_test`。

需要更新 Wails 绑定时在 `client/` 执行 `wails generate module`。生成绑定使用专门的无数据副作用入口，输出到 `client/frontend/wailsjs/`。开发运行的应用内版本显示开发默认值；发布工具会注入 `wails.json` 中的产品版本。

## 构建完整客户端

先完成依赖安装。下面以 Windows amd64 为例：

```sh
node client/tools/build.mjs --platform windows --arch amd64 --dry-run
node client/tools/build.mjs --platform windows --arch amd64
```

`--platform` 支持 `windows`、`linux`、`macos`；`--arch` 支持 `amd64`、`arm64`。Windows 可以从 amd64 构建 arm64；Linux/macOS 使用相应架构的原生构建环境。`--dry-run` 仅展示计划。

工具依次生成宿主绑定、构建前端、构建授权助手、验证助手、注入版本与助手摘要、构建 GUI、校验架构，再更新 `Bin/jeemi/<平台-架构>/`。失败保留旧发布目录。Windows GUI 保持 `asInvoker`，助手带 `requireAdministrator`；Linux 助手不依赖图形库。

macOS 默认采用 ad-hoc 签名，GUI 与助手同时编译 `jeemi_local_test` 标签。包内助手按固定 CDHash 授权，服务名为 `com.jeemi.Jeemi.NetworkHelper.LocalTest`；首次安装或更新由客户端发起管理员授权。此构建不需要证书、不提交公证，也不代表已经通过目标 Mac 的网络验收。

直接执行 `wails build` 可以生成 GUI，但完整的授权助手和摘要绑定需要上述构建入口。

## GitHub 发布

普通分支与 PR 运行源码检查。发布版本由本仓库的 GitHub Actions 自动编译、打包并发布到 Releases，支持手动运行和推送版本标签两种入口。

维护者手动发布步骤：

1. 确认待发布源码已进入本仓库，源码检查通过；`client/wails.json` 的 `info.productVersion` 为本次版本，`CHANGELOG.md` 中有对应且非空的 `## X.Y.Z` 条目。
2. 打开 [Actions → 构建并发布 Jeemi](https://github.com/bluevava/jeemi-desktop/actions/workflows/release.yml)，点击 **Run workflow**，选择包含待发布源码的分支（通常为 `main`），再确认运行。
3. 工作流自动读取版本并固定本次提交，执行 Windows、Linux、macOS 各 amd64/arm64 的测试、构建与归档。全部成功后创建缺失的 `vX.Y.Z` 标签、上传产物并公开 Release，无需提前手动创建 Release。

同版本已经成功公开发布时，准备阶段会显示“该版本已发布，跳过构建与发布”，后续构建与发布任务跳过。未发布的同名标签必须指向本次提交；指向其他提交时拒绝发布，不移动标签。六平台构建失败时，手动入口不会提前创建新标签；发布阶段失败留下的标签或草稿可通过重新运行原工作流继续处理。

推送与 `client/wails.json` 一致的 `vX.Y.Z` 标签仍会触发同一流程。手动入口与标签入口共用发布队列，避免同时修改 Release。手动工作流创建标签后在本次运行内继续发布，不依赖标签推送再次触发构建。

GitHub Actions 在托管的构建机器上读取本仓库并下载公开上游资产。系统工具路径通过该构建机器的环境变量解析，不依赖维护者的电脑目录或编辑器配置。发布任务使用仓库自身的 `GITHUB_TOKEN` 和明确声明的 `contents: write` 权限；当前 ad-hoc 签名无需证书 Secret。

### 发布时的离线资源

发布工作流在版本检查后运行一次 `client/tools/offline-snapshot.mjs`。六个构建任务共享同一份临时快照，普通开发、源码检查和不带 `--snapshot` 的构建均不下载这批文件。

| 文件 | 来源与校验 |
| --- | --- |
| mihomo | [官方最新稳定 Release](https://github.com/MetaCubeX/mihomo/releases/latest)，限定三段版本号和六个目标的精确文件名。按发布资产大小和 SHA-256 校验，核对同版本许可原文，保留官方压缩包、GPLv3 文本和对应版本源码链接。 |
| GeoSite.dat | [V2Fly domain-list-community](https://github.com/v2fly/domain-list-community) 的 `dlc.dat`，检查发布摘要、`.sha256sum` 和 MIT 许可原文。 |
| geoip.metadb、ASN.mmdb | [DB-IP Country Lite](https://db-ip.com/db/download/ip-to-country-lite) 和 [ASN Lite](https://db-ip.com/db/download/ip-to-asn-lite)，按 [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) 署名。仅从 DB-IP 下载，使用[独立发布记录](https://github.com/lwpk110/free-geoip-databases/releases)核对同月解压文件的大小及 SHA-256，并检查数据库类型。 |

快照保存到新目录。以下示例在支持 Bash 的 Windows 构建宿主上执行，`RUNNER_TEMP` 指向本次任务的临时目录。其他目标替换平台与架构即可。矩阵构建时下载同一份快照，不重复运行第一条命令。

```sh
node client/tools/offline-snapshot.mjs "$RUNNER_TEMP/jeemi-offline"
node client/tools/build.mjs --platform windows --arch amd64 --snapshot "$RUNNER_TEMP/jeemi-offline"
node client/tools/release.mjs pack windows amd64 "$RUNNER_TEMP/jeemi-offline"
```

带快照的构建会在临时数据目录验证核心、默认 GEO 库与 `private`、`cn` 分类。Windows ARM64 交叉构建只验证归档、解包和处理器架构，共用数据由原生任务检查。构建时将校验信息绑定到 GUI 和 macOS 助手。完整包在独立目录加入 `JeemiOffline/`，macOS 放入应用的 `Contents/Resources/` 后重新签名并验证。

每个目标生成默认推荐的 `-Full` 完整包及原文件名的自动更新精简包。发布前核对 12 个归档、各自的摘要与清单、离线资源及六个目标的快照一致性。下载或核验失败时停止发布。

`Bin/jeemi/` 保留常规发布目录；GitHub 专用 ZIP 或 tar.gz、归档摘要及版本清单位于 `Bin/github/`。macOS 使用 `ditto` 归档，Linux 使用 tar.gz 保留执行权限。下载后的包包含自己的 `SHA256SUMS`，Release 另附所有归档的总摘要。

Windows ZIP 使用系统目录中的 `System32\tar.exe`（bsdtar），避免 Git Bash 的同名 GNU tar 把盘符当成远程地址。运行构建工具时须保留 Windows 的 `SystemRoot` 或 `WINDIR` 环境变量。工具与 ZIP 格式说明见 [Microsoft tar 文档](https://learn.microsoft.com/en-us/windows/tar/)。

发布先建立草稿并上传全部文件，完成后才公开。失败可以重跑原工作流；已公开版本不覆盖，后续变更需要新版本。工作流运行结果证明构建与测试通过，不替代真实桌面、授权和网络场景验证。
