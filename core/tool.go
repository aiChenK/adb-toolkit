package core

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"time"
)

type LocalAddress struct {
	Name string `json:"name"`
	IP   string `json:"ip"`
}

func GetLocalIp() (string, error) {
	addresses, err := LocalAddresses()
	if err != nil {
		return "", err
	}
	return addresses[0].IP, nil
}

func LocalAddresses() ([]LocalAddress, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("获取网络接口列表失败: %w", err)
	}

	var addresses []LocalAddress
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&(net.FlagLoopback|net.FlagPointToPoint) != 0 || virtualInterface(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			return nil, fmt.Errorf("读取网卡 %s 失败: %w", iface.Name, err)
		}
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil || !ipnet.IP.IsGlobalUnicast() {
				continue
			}
			addresses = append(addresses, LocalAddress{Name: iface.Name, IP: ipnet.IP.String()})
		}
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("没有可用的局域网 IPv4 地址，请检查 Wi-Fi 或有线网络")
	}
	sort.SliceStable(addresses, func(i, j int) bool {
		return addressPriority(addresses[i].IP) < addressPriority(addresses[j].IP)
	})
	return addresses, nil
}

func virtualInterface(name string) bool {
	name = strings.ToLower(name)
	for _, part := range []string{"docker", "veth", "br-", "vmnet", "tailscale", "virbr", "tun", "tap", "bridge", "vboxnet", "awdl", "llw"} {
		if strings.Contains(name, part) {
			return true
		}
	}
	return false
}

func addressPriority(ip string) int {
	switch {
	case strings.HasPrefix(ip, "192.168."):
		return 0
	case strings.HasPrefix(ip, "10."), isPrivate172(net.ParseIP(ip)):
		return 1
	default:
		return 2
	}
}

func isPrivate172(ip net.IP) bool {
	if len(ip) == 4 || len(ip) == 16 {
		ip4 := ip.To4()
		if ip4 != nil && ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31 {
			return true
		}
	}
	return false
}

// CheckAdb 检查 adb 环境变量配置是否正常
func CheckAdb() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := runADB(ctx, "version")
	if err != nil {
		PrintWarn("⚠️ 请检查 Android Platform Tools 和 PATH 配置。adb version 失败: " + err.Error())
		return false
	}
	return true
}

// PrintErr 在终端打印红色错误信息
func PrintErr(msg string) {
	fmt.Print("\033[31m")
	fmt.Println(msg)
	fmt.Print("\033[0m")
}

// PrintWarn 在终端打印黄色警告信息
func PrintWarn(msg string) {
	fmt.Print("\033[33m")
	fmt.Println(msg)
	fmt.Print("\033[0m")
}

// PrintSuccess 在终端打印绿色成功信息
func PrintSuccess(msg string) {
	fmt.Print("\033[32m")
	fmt.Println(msg)
	fmt.Print("\033[0m")
}

// OpenBrowser 打开系统默认浏览器并访问指定 url
func OpenBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default: // Linux 等
		cmd = exec.Command("xdg-open", url)
	}

	_ = cmd.Start()
}

// PauseOnExit 在 Windows 环境下等待用户按回车后再退出，避免双击运行时控制台窗口闪退
func PauseOnExit() {
	if runtime.GOOS == "windows" {
		fmt.Println("\n--------------------------------------------------")
		fmt.Println("💡 提示: 按 Enter (回车键) 退出当前窗口...")
		var b [1]byte
		_, _ = os.Stdin.Read(b[:])
	}
}
