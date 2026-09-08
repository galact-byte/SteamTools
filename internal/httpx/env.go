package httpx

import (
	"os"
	"strings"
)

func envProxyURL() string {
	for _, k := range []string{"HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy", "ALL_PROXY", "all_proxy"} {
		v := strings.TrimSpace(os.Getenv(k))
		if v == "" {
			continue
		}
		if strings.Contains(v, "://") {
			return v
		}
		return "http://" + v
	}
	return ""
}
