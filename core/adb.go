package core

import (
	"adb-toolkit/dto/request"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

type DeviceInfo struct {
	ID          string `json:"id"`
	Model       string `json:"model"`
	Status      string `json:"status"`
	Type        string `json:"type"` // "usb" 或 "tcpip"
	TransportID string `json:"transportId,omitempty"`
}

var ErrADBTimeout = errors.New("ADB 命令执行超时，设备端结果未知")

const adbTimeout = 20 * time.Second

// Exec 的超时覆盖设备检查、重连和实际操作。
func Exec(ctx context.Context, form request.CommandForm) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, adbTimeout)
	defer cancel()

	if form.Op == "free" {
		args, err := freeCommandArgs(form.Cmd, form.Target)
		if err != nil {
			return "", err
		}
		return runADB(ctx, args...)
	}

	target := form.Target
	if target == "" {
		target = deviceAddress(form.Ip, form.Port)
	}
	switch form.Op {
	case "connect", "disconnect", "reconnect":
		if !isWirelessTarget(target) {
			return "", fmt.Errorf("请指定网络设备地址，例如 192.168.1.100:5555")
		}
		return deviceConnection(ctx, target, form.Op)
	}
	if isNetworkAddress(target) {
		if _, err := deviceConnection(ctx, target, "connect"); err != nil {
			return "", err
		}
	}

	args := []string{"-s", target, "shell"}
	switch form.Op {
	case "getProxy":
		return readProxy(ctx, target)
	case "setProxy":
		return changeProxy(ctx, target, form.ProxyAddr)
	case "delProxy":
		return changeProxy(ctx, target, "")
	case "listPackages":
		return listPackages(ctx, target)
	case "getAppInfo":
		return getAppInfo(ctx, target, form.PackageName)
	case "start", "restart":
		return launchApp(ctx, target, form.PackageName, form.Op == "restart")
	case "clear":
		args = append(args, "pm", "clear", form.PackageName)
	case "clearCache":
		// 部分 Android 版本打印帮助后仍以非零状态退出，以帮助中声明的选项为准。
		help, err := runADB(ctx, "-s", target, "shell", "pm", "help")
		if err != nil && (ctx.Err() != nil || !strings.Contains(help, "clear ")) {
			return help, err
		}
		if !strings.Contains(help, "--cache-only") {
			return "", fmt.Errorf("当前设备不支持单独清理缓存，未清除应用数据")
		}
		args = append(args, "pm", "clear", "--cache-only", form.PackageName)
	case "stop":
		args = append(args, "am", "force-stop", form.PackageName)
	case "getPackage":
		return getActivePackage(ctx, target)
	default:
		return "", fmt.Errorf("不支持的操作 %q", form.Op)
	}
	return runADB(ctx, args...)
}

func runADB(ctx context.Context, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "adb", args...)
	var out adbOutput
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	output := strings.TrimSpace(out.buf.String())
	if out.truncated {
		output += "\n[输出超过 1 MiB，已截断]"
	}
	if err == nil {
		return output, nil
	}
	switch ctx.Err() {
	case context.DeadlineExceeded:
		err = ErrADBTimeout
	case context.Canceled:
		err = fmt.Errorf("已取消执行，设备端结果未知")
	}
	if output != "" {
		err = fmt.Errorf("%w\n%s", err, output)
	}
	return output, err
}

type adbOutput struct {
	buf       bytes.Buffer
	truncated bool
}

func (o *adbOutput) Write(p []byte) (int, error) {
	// 超限后继续消费管道，避免 ADB 等待写入而无法退出。
	n := len(p)
	if left := (1 << 20) - o.buf.Len(); n > left {
		o.truncated = true
		p = p[:left]
	}
	o.buf.Write(p)
	return n, nil
}

func GetDevices(ctx context.Context) ([]DeviceInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, adbTimeout)
	defer cancel()
	output, err := runADB(ctx, "devices", "-l")
	if err != nil {
		var executable *exec.Error
		var path *os.PathError
		if errors.As(err, &executable) || errors.As(err, &path) {
			return nil, fmt.Errorf("无法启动 ADB，请安装 Android SDK Platform-Tools，检查 PATH 和执行权限后重启工具: %w", err)
		}
		return nil, fmt.Errorf("读取设备列表失败: %w", err)
	}

	// ADB 首次启动时可能在表头之前输出守护进程启动信息。
	_, rows, ok := strings.Cut(output, "List of devices attached")
	if !ok {
		return nil, fmt.Errorf("无法识别 adb devices 输出: %s", output)
	}
	devices := []DeviceInfo{}
	for _, line := range strings.Split(rows, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] == "*" {
			continue
		}
		devType := "usb"
		if isWirelessTarget(fields[0]) {
			devType = "tcpip"
		}
		dev := DeviceInfo{ID: fields[0], Status: fields[1], Type: devType}
		for _, field := range fields[2:] {
			if strings.HasPrefix(field, "model:") {
				dev.Model = strings.ReplaceAll(strings.TrimPrefix(field, "model:"), "_", " ")
			} else if strings.HasPrefix(field, "transport_id:") {
				dev.TransportID = strings.TrimPrefix(field, "transport_id:")
			}
		}
		devices = append(devices, dev)
	}
	return devices, nil
}

func deviceConnection(ctx context.Context, target, op string) (string, error) {
	status, err := deviceStatus(ctx, target)
	if err != nil {
		return "", err
	}
	if status == "device" && op == "connect" {
		return "设备已连接", nil
	}
	if status == "未连接" && op == "disconnect" {
		return "设备已断开", nil
	}
	if status == "offline" || (op != "connect" && status != "未连接") {
		output, err := runADB(ctx, "disconnect", target)
		if err != nil {
			return output, fmt.Errorf("断开设备 %s 失败: %w", target, err)
		}
		status, err = deviceStatus(ctx, target)
		if err != nil {
			return output, err
		}
		if status != "未连接" {
			return output, fmt.Errorf("设备 %s 未断开（%s）: %s", target, status, output)
		}
		if op == "disconnect" {
			return output, nil
		}
	}
	output, err := runADB(ctx, "connect", target)
	if err != nil {
		return output, fmt.Errorf("连接设备 %s 失败: %w", target, err)
	}
	status, err = deviceStatus(ctx, target)
	if err != nil {
		return output, err
	}
	if status != "device" {
		return output, fmt.Errorf("设备 %s 连接失败（%s）: %s", target, status, output)
	}
	return output, nil
}

func deviceStatus(ctx context.Context, target string) (string, error) {
	devices, err := GetDevices(ctx)
	if err != nil {
		return "", err
	}
	for _, dev := range devices {
		if dev.ID == target {
			if dev.Status == "unauthorized" {
				return "", fmt.Errorf("设备 %s 未授权，请在设备上允许调试", target)
			}
			return dev.Status, nil
		}
	}
	return "未连接", nil
}

func extractPackageName(output string) string {
	pkgRegex := regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9_]*(?:\.[a-zA-Z0-9_]+)+)/`)
	if match := pkgRegex.FindStringSubmatch(output); len(match) > 1 {
		return match[1]
	}
	return ""
}

func getActivePackage(ctx context.Context, target string) (string, error) {
	commands := []string{
		"dumpsys window | grep -E 'mCurrentFocus|mFocusedApp'",
		"dumpsys activity activities | grep -E 'mResumedActivity|topResumedActivity|ResumedActivity'",
		"dumpsys activity top",
	}
	for i, command := range commands {
		out, err := runADB(ctx, "-s", target, "shell", command)
		if err != nil {
			if ctx.Err() != nil || i == len(commands)-1 {
				return out, err
			}
			continue
		}
		if pkg := extractPackageName(out); pkg != "" {
			return pkg, nil
		}
	}
	return "", fmt.Errorf("未检测到当前正在运行的应用包名（请确认屏幕已解锁且应用处于前台）")
}
