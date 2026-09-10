//go:build windows

package steamlocal

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// InstallPath 定位本机 Steam 安装目录。
// 优先读注册表（Steam 安装时写入），失败时回落到常见默认路径。
func InstallPath() (string, error) {
	for _, probe := range []struct {
		key  registry.Key
		path string
		name string
	}{
		{registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"},
	} {
		k, err := registry.OpenKey(probe.key, probe.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		value, _, err := k.GetStringValue(probe.name)
		k.Close()
		if err != nil || value == "" {
			continue
		}
		value = filepath.FromSlash(value)
		if isSteamDir(value) {
			return value, nil
		}
	}

	for _, candidate := range defaultCandidates() {
		if isSteamDir(candidate) {
			return candidate, nil
		}
	}
	return "", ErrSteamNotFound
}

func defaultCandidates() []string {
	var out []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(env); base != "" {
			out = append(out, filepath.Join(base, "Steam"))
		}
	}
	return out
}

// isSteamDir 用 config 子目录存在与否判断这是不是真的 Steam 目录，
// 避免注册表残留指向已卸载的路径。
func isSteamDir(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "config"))
	return err == nil && info.IsDir()
}
