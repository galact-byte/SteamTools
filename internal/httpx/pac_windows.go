//go:build windows

package httpx

import (
	"net/url"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	modWinhttp                                = windows.NewLazySystemDLL("winhttp.dll")
	procWinHttpOpen                           = modWinhttp.NewProc("WinHttpOpen")
	procWinHttpCloseHandle                    = modWinhttp.NewProc("WinHttpCloseHandle")
	procWinHttpGetIEProxyConfigForCurrentUser = modWinhttp.NewProc("WinHttpGetIEProxyConfigForCurrentUser")
	procWinHttpGetProxyForUrl                 = modWinhttp.NewProc("WinHttpGetProxyForUrl")
	modKernel32                               = windows.NewLazySystemDLL("kernel32.dll")
	procLocalFree                             = modKernel32.NewProc("LocalFree")
)

const (
	winhttpAccessTypeDefaultProxy = 0
	winhttpAutoproxyAutoDetect    = 0x00000001
	winhttpAutoproxyConfigURL     = 0x00000002
	winhttpAutoDetectDHCP         = 0x00000001
	winhttpAutoDetectDNS          = 0x00000002
	winhttpAccessTypeNamedProxy   = 3
)

type ieProxyConfig struct {
	AutoDetect    int32
	AutoConfigUrl *uint16
	Proxy         *uint16
	ProxyBypass   *uint16
}

type autoProxyOptions struct {
	DwFlags                uint32
	DwAutoDetectFlags      uint32
	LpszAutoConfigUrl      *uint16
	LpReserved             uintptr
	DwReserved             uint32
	FAutoLogonIfChallenged int32
}

type winhttpProxyInfo struct {
	DwAccessType    uint32
	LpszProxy       *uint16
	LpszProxyBypass *uint16
}

var pacCache struct {
	mu   sync.Mutex
	at   time.Time
	host map[string]string
}

func systemPACURL() string {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue("AutoConfigURL")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(v)
}

func pacProxyForURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	host := strings.ToLower(u.Host)
	pacCache.mu.Lock()
	if pacCache.host != nil && time.Since(pacCache.at) < 5*time.Minute {
		if v, ok := pacCache.host[host]; ok {
			pacCache.mu.Unlock()
			return v
		}
	}
	pacCache.mu.Unlock()

	found := lookupWinHTTPProxy(raw)
	pacCache.mu.Lock()
	if pacCache.host == nil || time.Since(pacCache.at) >= 5*time.Minute {
		pacCache.host = map[string]string{}
		pacCache.at = time.Now()
	}
	pacCache.host[host] = found
	pacCache.mu.Unlock()
	return found
}

func lookupWinHTTPProxy(raw string) string {
	agent, err := windows.UTF16PtrFromString("SteamTools")
	if err != nil {
		return ieStaticProxy()
	}
	session, _, _ := procWinHttpOpen.Call(uintptr(unsafe.Pointer(agent)), winhttpAccessTypeDefaultProxy, 0, 0, 0)
	if session == 0 {
		return ieStaticProxy()
	}
	defer procWinHttpCloseHandle.Call(session)

	var cfg ieProxyConfig
	r, _, _ := procWinHttpGetIEProxyConfigForCurrentUser.Call(uintptr(unsafe.Pointer(&cfg)))
	if r != 0 {
		defer freeIEConfig(&cfg)
		if cfg.Proxy != nil {
			if p := firstProxyFromList(windows.UTF16PtrToString(cfg.Proxy)); p != "" {
				return p
			}
		}
	}

	opts := autoProxyOptions{FAutoLogonIfChallenged: 1}
	if cfg.AutoConfigUrl != nil && windows.UTF16PtrToString(cfg.AutoConfigUrl) != "" {
		opts.DwFlags = winhttpAutoproxyConfigURL
		opts.LpszAutoConfigUrl = cfg.AutoConfigUrl
	} else if cfg.AutoDetect != 0 {
		opts.DwFlags = winhttpAutoproxyAutoDetect
		opts.DwAutoDetectFlags = winhttpAutoDetectDHCP | winhttpAutoDetectDNS
	} else if pac := systemPACURL(); pac != "" {
		ptr, err := windows.UTF16PtrFromString(pac)
		if err != nil {
			return ""
		}
		opts.DwFlags = winhttpAutoproxyConfigURL
		opts.LpszAutoConfigUrl = ptr
	} else {
		return ""
	}

	target, err := windows.UTF16PtrFromString(raw)
	if err != nil {
		return ""
	}
	var info winhttpProxyInfo
	r, _, _ = procWinHttpGetProxyForUrl.Call(session, uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(&opts)), uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		return ""
	}
	defer freeProxyInfo(&info)
	if info.DwAccessType != winhttpAccessTypeNamedProxy || info.LpszProxy == nil {
		return ""
	}
	return firstProxyFromList(windows.UTF16PtrToString(info.LpszProxy))
}

func ieStaticProxy() string {
	var cfg ieProxyConfig
	r, _, _ := procWinHttpGetIEProxyConfigForCurrentUser.Call(uintptr(unsafe.Pointer(&cfg)))
	if r == 0 {
		return ""
	}
	defer freeIEConfig(&cfg)
	if cfg.Proxy == nil {
		return ""
	}
	return firstProxyFromList(windows.UTF16PtrToString(cfg.Proxy))
}

func firstProxyFromList(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	part := strings.Split(raw, ";")[0]
	part = strings.TrimSpace(part)
	if i := strings.IndexByte(part, '='); i >= 0 {
		part = strings.TrimSpace(part[i+1:])
	}
	if part == "" || strings.EqualFold(part, "DIRECT") {
		return ""
	}
	return ensureHTTP(part)
}

func freeIEConfig(cfg *ieProxyConfig) {
	localFree(unsafe.Pointer(cfg.AutoConfigUrl))
	localFree(unsafe.Pointer(cfg.Proxy))
	localFree(unsafe.Pointer(cfg.ProxyBypass))
}

func freeProxyInfo(info *winhttpProxyInfo) {
	localFree(unsafe.Pointer(info.LpszProxy))
	localFree(unsafe.Pointer(info.LpszProxyBypass))
}

func localFree(p unsafe.Pointer) {
	if p != nil {
		procLocalFree.Call(uintptr(p))
	}
}
