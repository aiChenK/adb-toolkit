package request

type CommandForm struct {
	Target      string `form:"target"` // ADB 序列号或完整网络地址
	Ip          string `form:"ip"`
	Port        string `form:"port"` //默认5555
	Op          string `form:"op" binding:"required,oneof=setProxy delProxy getProxy clear clearCache stop start restart getPackage listPackages getAppInfo connect disconnect reconnect free"`
	ProxyAddr   string `form:"proxyAddr"` //代理地址 setProxy可用
	PackageName string `form:"packageName"`
	Cmd         string `form:"cmd"`
}
