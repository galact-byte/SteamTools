//go:build windows

package httpx

import (
	"net/url"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func systemProxyURL() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err == nil {
		defer k.Close()
		enable, _, _ := k.GetIntegerValue("ProxyEnable")
		server, _, serr := k.GetStringValue("ProxyServer")
		if serr == nil {
			parsed := parseWinProxyServer(server)
			if parsed != "" && (enable == 1 || isLocalProxy(parsed)) {
				return parsed
			}
		}
	}
	if p := ieStaticProxy(); p != "" {
		return p
	}
	return envProxyURL()
}

func isLocalProxy(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func parseWinProxyServer(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.Contains(raw, "://") {
		return raw
	}
	if strings.Contains(raw, "=") {
		kv := map[string]string{}
		for _, part := range strings.Split(raw, ";") {
			part = strings.TrimSpace(part)
			k, v, ok := strings.Cut(part, "=")
			if !ok {
				continue
			}
			kv[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
		if v := kv["https"]; v != "" {
			return ensureHTTP(v)
		}
		if v := kv["http"]; v != "" {
			return ensureHTTP(v)
		}
		if v := kv["socks"]; v != "" {
			return "socks5://" + stripScheme(v)
		}
	}
	return ensureHTTP(raw)
}

func ensureHTTP(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if strings.Contains(v, "://") {
		return v
	}
	return "http://" + v
}

func stripScheme(v string) string {
	if i := strings.Index(v, "://"); i >= 0 {
		return v[i+3:]
	}
	return v
}
