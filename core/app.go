package core

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type AppInfo struct {
	VersionName string `json:"versionName"`
	VersionCode string `json:"versionCode"`
	Path        string `json:"path"`
}

func listPackages(ctx context.Context, target string) ([]string, error) {
	output, err := runADB(ctx, "-s", target, "shell", "pm", "list", "packages", "--user", "current")
	if err != nil {
		return nil, fmt.Errorf("读取已安装应用失败: %w", err)
	}
	packages := []string{}
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package:") {
			packages = append(packages, strings.TrimPrefix(line, "package:"))
		} else if line != "" {
			return nil, fmt.Errorf("读取已安装应用失败: %s", output)
		}
	}
	sort.Strings(packages)
	return packages, nil
}

var (
	versionName = regexp.MustCompile(`(?m)^[ \t]*versionName=([^\r\n]+)`)
	versionCode = regexp.MustCompile(`(?m)^[ \t]*versionCode=([0-9]+)`)
)

func getAppInfo(ctx context.Context, target, pkg string) (AppInfo, error) {
	var info AppInfo
	paths, err := runADB(ctx, "-s", target, "shell", "pm", "path", "--user", "current", pkg)
	if err != nil {
		return info, fmt.Errorf("未找到应用 %s 或无法读取安装路径: %w", pkg, err)
	}
	if !strings.HasPrefix(paths, "package:") {
		return info, fmt.Errorf("未找到应用 %s 的安装路径: %s", pkg, paths)
	}
	// 拆分安装包的第一行为主 APK，后续各行为 split APK。
	first, _, _ := strings.Cut(paths, "\n")
	info.Path = strings.TrimSpace(strings.TrimPrefix(first, "package:"))
	output, err := runADB(ctx, "-s", target, "shell", "dumpsys", "package", pkg)
	if err != nil {
		return info, fmt.Errorf("读取应用版本失败: %w", err)
	}
	if match := versionName.FindStringSubmatch(output); match != nil && match[1] != "null" {
		info.VersionName = match[1]
	}
	code := versionCode.FindStringSubmatch(output)
	if code == nil {
		return info, fmt.Errorf("无法读取 %s 的版本代码: %s", pkg, output)
	}
	info.VersionCode = code[1]
	return info, nil
}

var activityClass = regexp.MustCompile(`^[a-zA-Z0-9_.$]+$`)

func launchApp(ctx context.Context, target, pkg string, restart bool) (string, error) {
	intent := []string{"--user", "current", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.LAUNCHER"}
	resolve := append([]string{"-s", target, "shell", "cmd", "package", "resolve-activity", "--brief"}, intent...)
	output, err := runADB(ctx, append(resolve, "-p", pkg)...)
	if err != nil {
		return output, fmt.Errorf("查询桌面入口失败: %w", err)
	}
	component := launcherComponent(output, pkg)
	if component == "" {
		return output, fmt.Errorf("找不到 %s 的桌面入口，未停止应用: %s", pkg, output)
	}
	if restart {
		output, err = runADB(ctx, "-s", target, "shell", "am", "force-stop", "--user", "current", pkg)
		if err != nil {
			return output, fmt.Errorf("重启时停止应用失败: %w", err)
		}
		if output != "" {
			return output, fmt.Errorf("重启时停止应用返回异常: %s", output)
		}
	}

	start := append([]string{"-s", target, "shell", "am", "start", "-W"}, intent...)
	// Activity 名可能包含 $，需防止设备端 shell 将其作为变量展开。
	output, err = runADB(ctx, append(start, "-n", "'"+component+"'")...)
	if err != nil {
		return output, fmt.Errorf("启动应用失败: %w", err)
	}
	if !strings.Contains(output, "Status: ok") || strings.Contains(output, "Error:") {
		return output, fmt.Errorf("启动应用未成功: %s", output)
	}
	return output, nil
}

func launcherComponent(output, pkg string) string {
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		name, class, ok := strings.Cut(line, "/")
		if ok && name == pkg && activityClass.MatchString(class) {
			return line
		}
	}
	return ""
}
