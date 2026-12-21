package core

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strconv"
)

var proxyHost = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func ValidProxyAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil || (!proxyHost.MatchString(host) && net.ParseIP(host) == nil) {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

func readProxy(ctx context.Context, target string) (string, error) {
	output, err := runADB(ctx, "-s", target, "shell", "settings", "get", "global", "http_proxy")
	if err != nil {
		return output, err
	}
	if output == "null" || output == ":0" {
		return "", nil
	}
	if !ValidProxyAddress(output) {
		return "", fmt.Errorf("无法识别设备代理配置 %q", output)
	}
	return output, nil
}

func changeProxy(ctx context.Context, target, address string) (string, error) {
	value := address
	if value == "" {
		value = ":0"
	}
	output, err := runADB(ctx, "-s", target, "shell", "settings", "put", "global", "http_proxy", value)
	if err != nil {
		return output, fmt.Errorf("写入代理失败: %w", err)
	}
	if output != "" {
		return output, fmt.Errorf("写入代理返回异常: %s", output)
	}
	actual, err := readProxy(ctx, target)
	if err != nil {
		return "", fmt.Errorf("写入代理后回读失败，设备端结果未知: %w", err)
	}
	if actual != address {
		return actual, fmt.Errorf("代理回读不一致，预期 %q，实际 %q（空值表示未设置）", address, actual)
	}
	return actual, nil
}
