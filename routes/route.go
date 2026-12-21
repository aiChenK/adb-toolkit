package routes

import (
	"adb-toolkit/controllers"
	"adb-toolkit/dto/response"
	"net"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
)

func InitRoute(engine *gin.Engine) {
	engine.Use(checkOrigin)

	adbCtrl := &controllers.AdbController{}
	toolCtrl := &controllers.ToolController{}

	engine.POST("/adb", adbCtrl.Index)
	engine.GET("/devices", adbCtrl.Devices)
	engine.GET("/ip", toolCtrl.Ip)
}

// 直接拒绝跨站表单提交，仅移除 CORS 响应头无法阻止请求执行。
func checkOrigin(c *gin.Context) {
	host := (&url.URL{Host: c.Request.Host}).Hostname()
	origin := c.GetHeader("Origin")
	if (host != "localhost" && net.ParseIP(host) == nil) ||
		(origin != "" && origin != "http://"+c.Request.Host) {
		c.Abort()
		response.Fail(c, http.StatusForbidden, "请通过工具本身的页面访问")
	}
}
