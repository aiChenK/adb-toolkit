# 🛠️ ADB Toolkit (ADB 可视化调试工具箱)

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.20+-00ADD8?style=flat&logo=go" alt="golang" />
  <img src="https://img.shields.io/badge/Vue-3.x-4FC08D?style=flat&logo=vue.js" alt="vue" />
  <img src="https://img.shields.io/badge/Vite-8.x-646CFF?style=flat&logo=vite" alt="vite" />
  <img src="https://img.shields.io/badge/License-MIT-green" alt="license" />
</p>

**ADB Toolkit** 是一个基于 **Go (Gin) + Vue 3** 构建的轻量级、跨平台 Android 可视化调试工具箱。

> 💡 **项目说明**：本项目由原前后端独立项目 [aiChenK/adb-service](https://github.com/aiChenK/adb-service)（后端服务）与 [aiChenK/adb-web](https://github.com/aiChenK/adb-web)（前端界面）合并重构而来，采用单二进制架构打包分发。

通过现代化 Web 界面简化常用的 ADB 操作，支持多设备/客户端分组独立管理、已连接设备自动扫描、局域网抓包代理一键配置、应用进程/缓存清理与自由命令执行。内置静态资源打包机制，编译后仅为一个**绿色无依赖的单可执行文件**，启动后自动唤起浏览器使用。

---

## ✨ 核心特性

- 🖥️ **Web 可视化交互**：告别繁琐记忆 ADB 命令行，界面简洁直观，启动自动拉起浏览器。
- 📱 **设备连接与分组**
  - 查看型号、原始 ID、连接方式和状态。点选在线设备可填入当前分组并选为命令目标。无线设备可按地址连接、重连或断开。
  - 设备未授权时，请解锁设备并允许调试，然后点击「刷新设备」。设备离线时可重连无线设备，或重新插拔 USB 线后刷新。
- 🌐 **代理管理**
  - 点击「填充本机代理 IP」，选择网卡和 IPv4，输入 1–65535 的端口。默认只填当前组，也可选择「填充全部」。浏览器记住上次端口，填入后需点击「设置代理」才会写入设备。
  - 点击「刷新代理」读取设备端配置。设置、清除和恢复后会回读核对，网络能否连通仍需单独验证。
  - 当前标签页按设备保存首次修改前的代理，刷新页面后仍可恢复，关闭标签页后记录失效。原来没有代理时，恢复会清除代理。首次读取失败则停止写入。
- ⚡ **应用操作**
  - 通过「获取前台」或「选择应用」搜索已安装的包名。最近使用列表只展示当前设备已安装的应用。选择后显示版本号、版本代码和主 APK 路径，也可输入包名后点击「应用信息」。
  - 支持启动、停止和重启。重启会先确认桌面入口，再停止并启动应用，保留应用数据。
  - 仅在设备支持 `--cache-only` 时清理缓存。「清除数据」会删除应用登录状态和本地数据，执行前请核对设备与包名。
- 📝 **命令控制台与预置命令**：
  - 支持常用预置命令快捷选择（`devices`、`disconnect`、`pm list packages -3`、`dumpsys battery` 等）。
  - 可粘贴带 `adb` 前缀的命令。手写 `-s` 与所选设备冲突时会提示重选。`devices` 等全局命令无需指定目标，`disconnect` 只断开指定的网络设备。
  - 命令执行期间可在日志区取消。同一目标的操作完成后可再次提交，其他设备可同时操作。后端超时为 20 秒，单次命令保留前 1 MiB 输出。取消或超时后，请核对设备状态再决定是否重试。
  - 在命令框用 ↑ / ↓ 浏览本次页面的最近 20 条不同命令。刷新页面会清空历史，主动收藏的命令可从「快捷命令」再次选用。Logcat 快照读取最近 200 行后结束。
  - 分组下方保留最近 50 条执行日志，可按设备、关键词、结果筛选，展开长输出或复制。回填自由命令后请核对原目标与当前目标，再手动执行。折叠日志仍可取消运行中的任务。
- 📦 **单二进制便携分发**：前端静态资源通过 Go `embed` 完整内嵌，无需额外配置 Nginx 或 Node 环境。

---

## 🏗️ 目录结构

```text
adb-toolkit/
├── web/                  # 前端工程 (Vue 3 + Vite)
│   ├── src/              # 前端源码
│   ├── index.html        # 前端入口
│   ├── package.json
│   └── vite.config.js
├── controllers/          # Go 接口控制器
├── core/                 # ADB 执行核心与网络工具
├── dto/                  # 请求/响应数据结构
├── routes/               # Gin 路由与中间件定义
├── main.go               # 主入口（内嵌 web/dist）
├── go.mod                # Go 模块定义
├── Makefile              # 跨平台标准构建命令集
├── AGENTS.md             # 架构设计与 AI Agent 开发指引
└── README.md             # 项目说明文档
```

---

## 🚀 快速上手

### 1. 前置依赖
- [Go](https://go.dev/) (>= 1.20)
- [Node.js](https://nodejs.org/) (`^20.19.0 || >=22.12.0`) & npm
- 本机已配置并可正常运行 `adb` 环境变量

---

### 2. 启动与访问

默认监听 `127.0.0.1:8088`，浏览器仍打开 `http://localhost:8088`。本机可照常通过无线 ADB 连接 Android 设备。

如需让局域网内的其他电脑访问页面，可指定本机网卡的 IP，例如 `./bin/adb-toolkit -host=192.168.1.50 -port=8088`，再通过 `http://192.168.1.50:8088` 访问。仅在可信网络使用，服务没有登录认证，能连接该端口的用户可执行 ADB 命令。浏览器请求须与页面同源。

### 3. 本地开发与联调

首次开发或从 Vue CLI 迁移后，在项目根目录运行 `make build-web`，安装前端依赖并生成 Go 内嵌所需的 `web/dist`。

#### 方式一：一键同时启动前后端服务（推荐）
```bash
make dev
```
该命令会同时启动后端服务（端口 `8088`）与前端热重载服务（端口 `8080`），并在退出时自动终止前后端进程。

#### 方式二：分别在不同终端启动
- **启动后端服务**（默认监听 `http://localhost:8088`）：
  ```bash
  make dev-backend
  # 或直接运行: go run .
  ```
  > 支持自定义参数，例如：`go run . -port=9000 -no-browser=true`。

- **启动前端服务**（默认运行于 `http://localhost:8080`，已配置代理转发至 `:8088`）：
  ```bash
  make dev-frontend
  # 或进入 web 目录: cd web && npm run serve
  ```

---

### 4. 一键编译打包（生产环境）

通过 `Makefile` 构建前端并将静态产物内嵌到 Go 二进制中：

```bash
# 1. 编译当前平台单二进制文件 (输出至 bin/adb-toolkit)
make
# 也可指定版本号，输出至 bin/adb-toolkit-v1.0.0
make build VERSION=v1.0.0

# 2. 交叉编译 macOS (Apple Silicon + Intel)
make build-darwin VERSION=v1.0.0

# 3. 交叉编译 Linux (amd64)
make build-linux VERSION=v1.0.0

# 4. 交叉编译 Windows (amd64)
make build-windows VERSION=v1.0.0

# 5. 一键编译全平台发行包 (生成带版本号的多平台二进制)
make build-all VERSION=v1.0.0
# 或简写为: make build-all V=v1.0.0
```

编译完成后，只需将 `bin/` 下生成的单个可执行文件分发给使用者即可，双击直接运行！

---

> 📖 查看完整版本变更历史与详细说明，请参阅 [CHANGELOG.md](./CHANGELOG.md)。
