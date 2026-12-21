package main

import (
	"adb-toolkit/core"
	"adb-toolkit/routes"
	"embed"
	"flag"
	"fmt"
	"net"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed web/dist/*
var Static embed.FS

func main() {
	defer func() {
		if r := recover(); r != nil {
			core.PrintErr(fmt.Sprintf("\n💥 程序运行异常崩溃: %v", r))
			core.PauseOnExit()
		}
	}()

	hostFlag := flag.String("host", "127.0.0.1", "HTTP 服务监听 IP，默认仅限本机")
	portFlag := flag.String("port", "8088", "HTTP 服务监听端口")
	noBrowserFlag := flag.Bool("no-browser", false, "是否禁用自动打开浏览器")
	flag.Parse()

	host := net.ParseIP(*hostFlag)
	if host == nil {
		core.PrintErr("❌ -host 需要指定有效的监听 IP")
		core.PauseOnExit()
		return
	}

	core.CheckAdb()

	// 生产模式隐藏 gin 调试日志
	gin.SetMode(gin.ReleaseMode)

	// 创建路由引擎
	r := gin.New()
	r.Use(gin.Recovery())

	// 注册业务路由
	routes.InitRoute(r)

	// 静态资源服务 (内嵌前端产物)
	r.Use(routes.Serve("/", routes.EmbedFolder(Static, "web/dist")))
	r.NoRoute(func(c *gin.Context) {
		data, err := Static.ReadFile("web/dist/index.html")
		if err != nil {
			c.AbortWithError(http.StatusInternalServerError, err)
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	listener, err := net.Listen("tcp", net.JoinHostPort(host.String(), *portFlag))
	if err != nil {
		core.PrintErr(fmt.Sprintf("❌ 服务启动失败: %v", err))
		core.PauseOnExit()
		return
	}
	if !host.IsLoopback() {
		core.PrintWarn("⚠️ 已允许网络访问，能连接此服务的用户可直接执行 ADB 命令。请仅在可信网络使用。")
	}
	// 保留 localhost 作为默认页面来源，沿用浏览器中已有的分组配置。
	browserHost := host.String()
	if browserHost == "127.0.0.1" || host.IsUnspecified() {
		browserHost = "localhost"
	}
	serverURL := "http://" + net.JoinHostPort(browserHost, fmt.Sprint(listener.Addr().(*net.TCPAddr).Port))

	fmt.Println("==================================================")
	fmt.Println(" 🛠️  ADB Toolkit 可视化调试工具箱已启动")
	fmt.Printf(" 🌐 访问地址: %s\n", serverURL)
	fmt.Println("==================================================")

	if !*noBrowserFlag {
		go func() {
			core.OpenBrowser(serverURL)
		}()
	}

	if err := r.RunListener(listener); err != nil {
		core.PrintErr(fmt.Sprintf("❌ 服务启动失败: %v", err))
		core.PauseOnExit()
	}
}
