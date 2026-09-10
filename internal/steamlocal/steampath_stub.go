//go:build !windows

package steamlocal

// InstallPath 在非 Windows 平台上不支持：本工具面向 Windows 上的 Steam 客户端。
func InstallPath() (string, error) {
	return "", ErrSteamNotFound
}
