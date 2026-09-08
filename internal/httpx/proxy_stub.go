//go:build !windows

package httpx

func systemProxyURL() string {
	return envProxyURL()
}
