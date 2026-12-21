package controllers

import (
	"adb-toolkit/core"
	"adb-toolkit/dto/request"
	"adb-toolkit/dto/response"
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

type AdbController struct{}

var packageName = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z0-9_]+)*$`)

// Index 执行 ADB 指令
func (c *AdbController) Index(ctx *gin.Context) {
	var commandForm request.CommandForm
	if err := ctx.ShouldBind(&commandForm); err != nil {
		response.Fail(ctx, http.StatusBadRequest, "请求参数无效: "+err.Error())
		return
	}

	commandForm.Target = strings.TrimSpace(commandForm.Target)
	commandForm.Ip = strings.TrimSpace(commandForm.Ip)
	commandForm.Port = strings.TrimSpace(commandForm.Port)
	commandForm.PackageName = strings.TrimSpace(commandForm.PackageName)
	commandForm.ProxyAddr = strings.TrimSpace(commandForm.ProxyAddr)
	commandForm.Cmd = strings.TrimSpace(commandForm.Cmd)
	if commandForm.Op != "free" && commandForm.Target == "" && commandForm.Ip == "" {
		response.Fail(ctx, http.StatusBadRequest, "设备地址或序列号不能为空")
		return
	}

	switch commandForm.Op {
	case "setProxy":
		if !core.ValidProxyAddress(commandForm.ProxyAddr) {
			response.Fail(ctx, http.StatusBadRequest, "请填写主机名或 IP 加端口，端口范围 1–65535")
			return
		}
	case "clear", "clearCache", "stop", "start", "restart", "getAppInfo":
		if !packageName.MatchString(commandForm.PackageName) {
			response.Fail(ctx, http.StatusBadRequest, "请指定一个有效的应用包名")
			return
		}
	}

	output, err := core.Exec(ctx.Request.Context(), commandForm)
	if err != nil {
		status := http.StatusOK
		if errors.Is(err, core.ErrADBTimeout) {
			status = http.StatusGatewayTimeout
		}
		response.FailWithData(ctx, status, err.Error(), output)
		return
	}

	response.Success(ctx, output)
}

// Devices 获取当前连接的所有 ADB 设备
func (c *AdbController) Devices(ctx *gin.Context) {
	devices, err := core.GetDevices(ctx.Request.Context())
	if err != nil {
		response.FailWithData(ctx, http.StatusOK, err.Error(), []core.DeviceInfo{})
		return
	}

	response.Success(ctx, devices)
}
