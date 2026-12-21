package core

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

// 兼容旧版 ip + port 表单。已包含端口的地址和 ADB 序列号保持原样。
func deviceAddress(ip, port string) string {
	if net.ParseIP(ip) != nil || ip == "localhost" {
		if port == "" {
			port = "5555"
		}
		return net.JoinHostPort(ip, port)
	}
	return ip
}

func isNetworkAddress(target string) bool {
	host, port, err := net.SplitHostPort(target)
	if err != nil || host == "" || strings.ContainsAny(host, " \t\r\n") {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

func isWirelessTarget(target string) bool {
	return isNetworkAddress(target) || strings.HasSuffix(strings.TrimSuffix(target, "."), "._adb-tls-connect._tcp")
}

// 只处理子命令之前的 ADB 选项，保留 shell 内部的 -s 和引号参数。
func freeCommandArgs(cmd, target string) ([]string, error) {
	args := parseCommandArgs(cmd)
	if len(args) > 0 && args[0] == "adb" {
		args = args[1:]
	}

	var options []string
	var selector string
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		flag := args[0]
		args = args[1:]
		// ADB 也接受 -s1234 和 -t1 这样的紧凑写法。
		if len(flag) > 2 && (flag[:2] == "-s" || flag[:2] == "-t") && flag[2] >= '0' && flag[2] <= '9' {
			args = append([]string{flag[2:]}, args...)
			flag = flag[:2]
		}
		switch flag {
		case "-s", "-t", "-H", "-P", "-L", "--one-device":
			if len(args) == 0 {
				return nil, fmt.Errorf("选项 %s 缺少参数", flag)
			}
			value := args[0]
			args = args[1:]
			if flag != "-s" {
				options = append(options, flag, value)
				if flag == "-t" {
					selector = flag
				}
				continue
			}
			if value == "" {
				return nil, fmt.Errorf("选项 -s 缺少设备序列号")
			}
			if target != "" && target != value {
				return nil, fmt.Errorf("命令中的 -s %s 与目标 %s 冲突，请重新选择目标或删除 -s", value, target)
			}
			target = value
		case "-d", "-e":
			selector = flag
			options = append(options, flag)
		default:
			options = append(options, flag)
		}
	}

	// wait-for-* 可以作为其他命令的前缀。
	if len(args) > 1 && strings.HasPrefix(args[0], "wait-for-") {
		options = append(options, args[0])
		args = args[1:]
	}
	if len(args) == 0 {
		if len(options) > 0 {
			return options, nil
		}
		return nil, fmt.Errorf("命令内容不可为空")
	}
	if target != "" && selector != "" {
		return nil, fmt.Errorf("命令中的 %s 与所选设备冲突，请只指定一个目标", selector)
	}
	switch args[0] {
	case "devices", "version", "help", "start-server", "kill-server", "server-status", "connect", "pair", "mdns", "host-features":
		return append(options, args...), nil
	case "disconnect":
		// disconnect 只认位置参数，省略地址会断开所有网络设备。
		if len(args) > 2 {
			return nil, fmt.Errorf("disconnect 只能指定一个网络设备")
		}
		if len(args) == 2 {
			address := deviceAddress(args[1], "")
			if target != "" && address != target {
				return nil, fmt.Errorf("断开地址 %s 与目标 %s 冲突，请核对设备", address, target)
			}
			target = address
		}
		if !isWirelessTarget(target) {
			return nil, fmt.Errorf("请指定要断开的网络设备地址，例如 192.168.1.100:5555")
		}
		return append(options, "disconnect", target), nil
	}

	if target != "" {
		options = append([]string{"-s", target}, options...)
	}
	return append(options, args...), nil
}

// parseCommandArgs 解析带引号的命令行参数
func parseCommandArgs(cmdStr string) []string {
	var args []string
	var current strings.Builder
	var quote rune
	started := false
	for _, r := range cmdStr {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
			started = true
		case quote == 0 && (r == ' ' || r == '\t'):
			if started {
				args = append(args, current.String())
				current.Reset()
				started = false
			}
		default:
			current.WriteRune(r)
			started = true
		}
	}
	if started {
		args = append(args, current.String())
	}
	return args
}
