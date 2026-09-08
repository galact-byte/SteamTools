//go:build !windows

package httpx

func systemPACURL() string { return "" }

func pacProxyForURL(raw string) string { return "" }
