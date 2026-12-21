package controllers

import (
	"adb-toolkit/core"
	"adb-toolkit/dto/response"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ToolController struct{}

// Ip 获取本机局域网 IP
func (c *ToolController) Ip(ctx *gin.Context) {
	if ctx.Query("all") == "1" {
		addresses, err := core.LocalAddresses()
		if err != nil {
			response.Fail(ctx, http.StatusOK, err.Error())
			return
		}
		response.Success(ctx, addresses)
		return
	}
	ip, err := core.GetLocalIp()
	if err != nil {
		response.Fail(ctx, http.StatusOK, err.Error())
		return
	}

	response.Success(ctx, ip)
}
