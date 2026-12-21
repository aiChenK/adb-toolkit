# ADB Toolkit

轻量级、跨平台的 Android 可视化调试工具。Go + Gin 提供本地 HTTP 服务，Vue 3 + Vite 8 构建前端，使用原生 HTML 控件和 Fetch API。

生产环境通过 `//go:embed web/dist/*` 将前端内嵌到单个 Go 二进制文件，运行时需要系统可执行 `adb`。

项目介绍、使用说明及完整构建示例见 [README.md](README.md)。

## 1. 模块职责

- `main.go` 负责启动参数、监听地址、静态资源内嵌和浏览器唤起。
- `routes/` 负责路由与同源校验，`controllers/` 负责请求绑定、参数校验和响应，`dto/` 定义接口契约。
- `core/adb.go` 负责 ADB 进程、设备扫描与连接管理，`core/command.go` 负责地址解析和自由命令定向。
- `core/app.go` 负责应用查询与启动，`core/proxy.go` 负责代理读写与回读核对，`core/tool.go` 负责本机网络和系统工具。
- `web/src/components/AdbForm.vue` 统一管理分组、设备状态、命令执行、取消和日志。
- `web/src/api/` 负责接口调用及响应数据校验，`web/src/utils/` 下的 `http.js`、`device.js`、`storage.js` 分别负责请求、设备识别和本地存储。

## 2. 接口与访问约束

默认监听 `127.0.0.1:8088`，浏览器使用 `localhost` 访问，保留已有浏览器存储。通过 `-host` 显式开放网络访问，服务没有登录认证，非回环监听须提示风险。

保留 `routes/route.go` 对 Host 和 Origin 的校验。Vite 开发代理须保留页面 Host。新增接口时同步检查 `web/vite.config.js` 的代理规则。

API 统一返回 `{ success, errMessage, data }`。HTTP 200 也可能表示业务失败，前端须检查 `success` 并展示具体错误。

- `POST /adb` 支持表单和 JSON。`op` 及请求字段见 `dto/request/Command.go`。新增操作时同步检查请求白名单、控制器校验、后端分发和前端响应类型。
- `GET /devices` 返回设备数组，保留 `id`、`status`、`type`、`model` 和可选的 `transportId`。未知型号返回空字符串。`type` 保持 `usb` / `tcpip`，前端按 `emulator-` 前缀识别模拟器。区分读取失败与设备列表为空。
- `GET /ip` 返回单个 IPv4 字符串，`GET /ip?all=1` 返回 `{ name, ip }` 数组。无候选时返回可读错误，前端保留已有表单值。

## 3. ADB 操作约束

### 设备与命令

- 优先使用 `target` 指定原始序列号或完整网络地址。分组操作兼容旧版 `ip`、`port` 字段，默认端口为 `5555`。禁止给序列号、模拟器或完整地址重复拼接端口。
- 分组使用稳定 ID 标识。删除已选分组或已选设备失效后必须重新选择目标，避免误操作其他设备。
- `connect`、`disconnect`、`reconnect` 只操作指定无线地址或无线调试服务名，操作后核对设备状态。未授权时提示用户允许调试。
- **严禁执行无目标的 `adb disconnect`**，包括异常重连和自由命令。断开时必须使用 `adb disconnect <target>`。
- `free` 支持可选 `target` 和带 `adb` 前缀的 `cmd`。使用 `parseCommandArgs` 或参数切片，保留引号和子命令参数，禁止简单按空格切分。
- 由后端统一处理命令定向和目标冲突。全局命令无需追加 `-s`，不得将 shell 子命令内部的 `-s` 识别为设备选择器。
- 前端按实际执行目标管理运行状态。手写目标、下拉选择和设备组指向同一设备时禁止重复提交，不同设备可并行，取消或完成仅释放对应任务。
- 设备检查、重连和实际操作共享 20 秒后端超时，前端请求超时 25 秒。取消和超时须提示设备端结果未知。
- 同时捕获 stdout 和 stderr，非零退出时保留具体错误并展示在执行日志。单次 ADB 输出保留前 1 MiB，超限时继续消费输出并提示截断。
- 自由命令历史仅保留在当前页面，主动收藏的命令可持久化。日志回填需提示原目标和当前目标，禁止自动执行。

### 代理管理

- `getProxy`、`setProxy`、`delProxy` 操作设备全局 HTTP 代理。`proxyAddr` 使用主机名或 IP 加端口，端口范围为 1–65535。
- 填充本机代理只修改表单，默认仅填当前组。显式设置后才写入设备。
- 清除代理写入 `:0`，未设置时统一返回空字符串。写入后必须回读核对，区分写入失败、回读失败和值不一致。回读一致仅代表配置生效。
- 当前标签页按设备在 `sessionStorage` 保存首次修改前的代理，包括空值。首次读取或保存失败时停止写入。
- 恢复原代理复用设置或清除操作，恢复成功后删除对应记录。不得覆盖其他设备的原代理。

### 应用管理

- `getPackage` 获取前台包名。`listPackages` 返回当前 Android 用户已安装的包名字符串数组。
- `getAppInfo` 按 `packageName` 返回 `versionName`、`versionCode`、`path` 三个字符串，路径取主 APK。其余 `/adb` 操作除 `listPackages` 外，成功时均返回字符串。
- 最近使用的应用按当前设备安装情况筛选。切换设备或包名后清除旧详情，避免旧请求结果覆盖当前选择。
- `start`、`restart` 先解析目标应用的桌面入口。重启必须确认入口有效后才能停止应用。`stop` 强制停止指定应用。
- `clearCache` 仅清理缓存，设备不支持 `--cache-only` 时返回错误，禁止降级为清除数据。
- `clear` 会删除应用数据，前端必须先展示设备和包名并取得确认，取消时不得发送请求。

## 4. 开发与验证

开发环境需要 Go、Node.js `^20.19.0 || >=22.12.0`、npm 和 adb。前端环境说明见 [web/README.md](web/README.md)。

在项目根目录执行：

| 命令 | 用途 |
| --- | --- |
| `make help` | 查看构建命令 |
| `make build-web` | 安装前端依赖并生成 `web/dist/` |
| `make dev` | 同时启动前后端开发服务 |
| `make dev-backend` / `make dev-frontend` | 分别启动后端 8088、前端 8080 |
| `make` | 构建前端并编译当前平台二进制到 `bin/` |
| `make build-app` | 仅编译 Go 二进制，使用已有前端产物 |
| `make build-all VERSION=vX.Y.Z` | 交叉编译多平台产物，支持 `V` 简写 |
| `make clean` | 删除 `bin/` 和 `web/dist/` |

- 前端业务代码位于 `web/src/`，入口和构建配置分别为 `web/index.html`、`web/vite.config.js`。禁止手动修改 `web/dist/`。
- 首次启动后端或清理产物后，先执行 `make build-web`。前端依赖已安装时，可用 `npm --prefix web run build` 重新生成产物。
- Go 编译依赖内嵌资源，验证二进制打包前确保 `web/dist/` 已更新。
- 按改动范围选择前端构建、`go vet ./...` 或 Go 编译验证。`make test` 会执行 `go test -v ./...`，包含依赖本机网络环境的测试，不作为默认验证命令。
- `make dev` 和 `make dev-backend` 默认自动打开浏览器。需要禁用时使用 `go run . -no-browser=true`。

## 5. 提交与发布

- 禁止提交 `node_modules/`、`web/dist/`、平台编译包及其他大型二进制文件。新增环境产物及时补充 `.gitignore`。
- 更新或发布 `vX.Y.Z` 时，同步维护以下文件：
  - `CHANGELOG.md` 顶部新增对应版本、发布日期和变更说明，按 Added、Changed、Fixed 等分类，用简短语句概括核心变化。
  - `web/package.json` 的 `version` 更新为 `X.Y.Z`。
  - `web/package-lock.json` 的顶层 `version` 和 `packages[""].version` 同步更新。
- `make build-all` 仅生成本地构建产物。推送 `v*` 标签会触发 `.github/workflows/release.yml`，自动构建并发布 GitHub Release。
- 除非用户明确要求，版本更新不执行提交、打标签或推送。
