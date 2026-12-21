# ADB Toolkit 前端

使用 Vue 3 和 Vite。需要 Node.js `^20.19.0 || >=22.12.0` 和 npm。

在 `web` 目录执行以下命令。

```bash
npm ci              # 按锁文件安装依赖
npm run serve       # 启动开发服务，默认地址为 http://localhost:8080
npm run build       # 构建到 dist，不生成生产 Source Map
```

[vite.config.js](./vite.config.js) 将 `/adb`、`/devices` 和 `/ip` 代理至 `http://127.0.0.1:8088`，保留开发页面的 Host 以便后端校验请求来源。

## 更新日志

### 2024-03-18

* 增加结果展示区，成功/失败颜色区分，支持清空

### 2024-03-15

* 支持获取本机“以太网”接口ipv4地址，并填充到所有分组

### 2024-03-14

* 支持分组关闭
* 自由命令抽离，支持预置命令
* 自由命令支持指定设备执行
