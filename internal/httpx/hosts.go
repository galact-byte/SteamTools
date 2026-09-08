package httpx

import "strings"

func IsSteamHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	if i := strings.IndexByte(h, ':'); i >= 0 {
		h = h[:i]
	}
	if h == "store.steampowered.com" || h == "api.steampowered.com" || h == "steamcommunity.com" {
		return true
	}
	return strings.HasSuffix(h, ".steampowered.com") || strings.HasSuffix(h, ".steamcommunity.com")
}
