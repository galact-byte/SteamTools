package httpx

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
)

const (
	steamPingURL         = "https://api.steampowered.com/ISteamWebAPIUtil/GetServerInfo/v1/"
	storePingURL         = "https://store.steampowered.com/api/appdetails?appids=10&filters=basic&cc=CN"
	communityPingURL     = "https://steamcommunity.com/"
	StoreUnreachableMsg  = "当前网络无法连接Steam商店，请检查代理配置"
	storePingCacheWindow = 15 * time.Second
)

var storePing struct {
	mu sync.Mutex
	at time.Time
	ok bool
}

func TestConnection() (out models.ProxyTestResult) {
	defer func() {
		if rec := recover(); rec != nil {
			out = failResult(proxyLabel(), "代理测试失败，请检查代理地址是否正确")
		}
	}()
	label := proxyLabel()
	apiOK := pingURL(steamPingURL, "application/json")
	storeOK := pingURL(storePingURL, "application/json")
	communityOK := pingURL(communityPingURL, "text/html")
	if apiOK && storeOK {
		msg := fmt.Sprintf("代理测试成功，代理地址 %s（WebAPI 与商店接口均可达）", label)
		if !communityOK {
			msg += "。steamcommunity.com 暂不可达，不影响商店补全"
		}
		return models.ProxyTestResult{OK: true, Proxy: label, Message: msg}
	}
	if apiOK && !storeOK {
		return failResult(label, "Steam WebAPI 可达，商店接口失败。请确认代理放行 store.steampowered.com")
	}
	if !apiOK && storeOK {
		return failResult(label, "商店接口可达，Steam WebAPI 失败。请确认代理放行 api.steampowered.com")
	}
	return failResult(label, "代理测试失败，请检查代理地址是否正确")
}

func CheckStore() bool {
	storePing.mu.Lock()
	defer storePing.mu.Unlock()
	if time.Since(storePing.at) < storePingCacheWindow {
		return storePing.ok
	}
	ok := pingURL(storePingURL, "application/json")
	storePing.at = time.Now()
	storePing.ok = ok
	return ok
}

func pingURL(raw, accept string) bool {
	req, err := http.NewRequest(http.MethodGet, raw, nil)
	if err != nil {
		return false
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "SteamTools/1.0")
	if strings.Contains(raw, "store.steampowered.com") || strings.Contains(raw, "steamcommunity.com") {
		req.Header.Set("Referer", "https://store.steampowered.com/")
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	}
	resp, err := Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode >= 200 && resp.StatusCode < 400
}

func proxyLabel() string {
	label, _ := EffectiveProxy(Current())
	return label
}

func failResult(label, message string) models.ProxyTestResult {
	return models.ProxyTestResult{
		OK:      false,
		Proxy:   label,
		Message: message,
	}
}
