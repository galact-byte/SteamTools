package httpx

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"golang.org/x/net/proxy"
)

var (
	clientMu    sync.Mutex
	cached      *http.Client
	cachedStamp string
)

func invalidateClient() {
	clientMu.Lock()
	cached = nil
	cachedStamp = ""
	clientMu.Unlock()
}

func Client() *http.Client {
	s := Current()
	stamp := fmt.Sprintf("%v|%s|%s|%d", s.Enabled, s.Mode, s.ProxyURL, s.TimeoutSec)
	clientMu.Lock()
	defer clientMu.Unlock()
	if cached != nil && cachedStamp == stamp {
		return cached
	}
	cached = buildClient(s)
	cachedStamp = stamp
	return cached
}

func Do(req *http.Request) (*http.Response, error) {
	return Client().Do(req)
}

func noProxy(*http.Request) (*url.URL, error) { return nil, nil }

func buildClient(s Settings) *http.Client {
	timeout := time.Duration(s.TimeoutSec) * time.Second
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.Proxy = noProxy

	raw := effectiveRawURL(s)
	u, err := url.Parse(raw)
	if err == nil && isSOCKS(u) {
		d, derr := socksContextDialer(u, timeout)
		tr.Proxy = noProxy
		if derr != nil {
			tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
				return nil, derr
			}
		} else {
			tr.DialContext = d.DialContext
		}
	} else {
		tr.Proxy = proxyFunc(s)
	}

	hs := timeout / 2
	if hs > 10*time.Second {
		hs = 10 * time.Second
	}
	if hs < 5*time.Second {
		hs = 5 * time.Second
	}
	tr.TLSHandshakeTimeout = hs
	tr.ResponseHeaderTimeout = timeout
	tr.IdleConnTimeout = 90 * time.Second
	return &http.Client{Timeout: timeout, Transport: tr}
}

func proxyFunc(s Settings) func(*http.Request) (*url.URL, error) {
	return func(req *http.Request) (*url.URL, error) {
		return resolveProxyURL(s, req)
	}
}

func resolveProxyURL(s Settings, req *http.Request) (*url.URL, error) {
	if !s.Enabled || s.Mode == ModeDirect {
		return nil, nil
	}
	host := ""
	if req != nil && req.URL != nil {
		host = req.URL.Host
	}
	if s.Mode == ModeCustom && s.ProxyURL != "" {
		u, err := url.Parse(s.ProxyURL)
		if err != nil || isSOCKS(u) {
			return nil, nil
		}
		return u, nil
	}

	try := []string{effectiveRawURL(s)}
	if req != nil && req.URL != nil {
		try = append(try, pacProxyForURL(req.URL.String()))
		if IsSteamHost(host) {
			try = append(try,
				pacProxyForURL("https://api.steampowered.com/"),
				pacProxyForURL("https://store.steampowered.com/"),
				pacProxyForURL("https://steamcommunity.com/"),
			)
		}
	}
	try = append(try, envProxyURL())

	var first *url.URL
	for _, raw := range try {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" || isSOCKS(u) {
			continue
		}
		if first == nil {
			first = u
		}
		if IsSteamHost(host) {
			return u, nil
		}
		return u, nil
	}
	if IsSteamHost(host) && first != nil {
		return first, nil
	}
	return first, nil
}

func effectiveRawURL(s Settings) string {
	if !s.Enabled || s.Mode == ModeDirect {
		return ""
	}
	if s.Mode == ModeCustom {
		return s.ProxyURL
	}
	return systemProxyURL()
}

func isSOCKS(u *url.URL) bool {
	if u == nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "socks", "socks5", "socks5h":
		return true
	default:
		return false
	}
}

func socksContextDialer(u *url.URL, timeout time.Duration) (proxy.ContextDialer, error) {
	var auth *proxy.Auth
	if u.User != nil {
		pass, _ := u.User.Password()
		auth = &proxy.Auth{User: u.User.Username(), Password: pass}
	}
	base := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	addr := u.Host
	d, err := proxy.SOCKS5("tcp", addr, auth, base)
	if err != nil {
		return nil, err
	}
	cd, ok := d.(proxy.ContextDialer)
	if !ok {
		return nil, fmt.Errorf("socks5 拨号器不可用")
	}
	return cd, nil
}

func Annotate(err error, base error) error {
	if err == nil {
		return nil
	}
	raw := err.Error()
	if Classify(err) == KindTimeout {
		return fmt.Errorf("%w: 请求超时 (%s)", base, raw)
	}
	if UsingProxy() {
		return fmt.Errorf("%w: 代理连接异常，请检查代理配置 (%s)", base, raw)
	}
	return fmt.Errorf("%w: 直连访问Steam接口失败，请开启代理 (%s)", base, raw)
}
