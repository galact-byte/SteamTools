package httpx

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"SteamTools/internal/settings"
)

const (
	ModeSystem = "system"
	ModeCustom = "custom"
	ModeDirect = "direct"
)

type Settings struct {
	Version    int    `json:"version"`
	Enabled    bool   `json:"enabled"`
	Mode       string `json:"mode"`
	ProxyURL   string `json:"proxyUrl"`
	TimeoutSec int    `json:"timeoutSec"`
}

var (
	mu      sync.Mutex
	current Settings
	loaded  bool
)

func filePath() string {
	return filepath.Join(settings.ConfigDir(), "network.json")
}

func DefaultSettings() Settings {
	return Settings{
		Version:    1,
		Enabled:    true,
		Mode:       ModeSystem,
		TimeoutSec: 20,
	}
}

func Load() Settings {
	mu.Lock()
	defer mu.Unlock()
	return loadLocked()
}

func loadLocked() Settings {
	if loaded {
		return current
	}
	current = readFile()
	loaded = true
	return current
}

func Current() Settings {
	return Load()
}

func Save(s Settings) (Settings, error) {
	s, err := Normalize(s)
	if err != nil {
		return s, err
	}
	s.Version = 1
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return s, err
	}
	raw, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return s, err
	}
	if err := os.WriteFile(filePath(), raw, 0o600); err != nil {
		return s, err
	}
	mu.Lock()
	current = s
	loaded = true
	mu.Unlock()
	invalidateClient()
	return s, nil
}

func readFile() Settings {
	def := DefaultSettings()
	raw, err := os.ReadFile(filePath())
	if err != nil {
		return def
	}
	var s Settings
	if json.Unmarshal(raw, &s) != nil {
		return def
	}
	s, err = Normalize(s)
	if err != nil {
		def.ProxyURL = s.ProxyURL
		return def
	}
	return s
}

func Normalize(s Settings) (Settings, error) {
	s.Mode = strings.ToLower(strings.TrimSpace(s.Mode))
	if s.Mode != ModeSystem && s.Mode != ModeCustom && s.Mode != ModeDirect {
		s.Mode = ModeSystem
	}
	if s.TimeoutSec < 10 {
		s.TimeoutSec = 20
	}
	if s.TimeoutSec > 60 {
		s.TimeoutSec = 60
	}
	s.ProxyURL = strings.TrimSpace(s.ProxyURL)
	if s.Mode == ModeCustom && s.Enabled && s.ProxyURL != "" {
		if err := ValidateProxyURL(s.ProxyURL); err != nil {
			return s, err
		}
	}
	return s, nil
}

func ValidateProxyURL(raw string) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fmt.Errorf("请填写代理地址")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Scheme == "" {
		return fmt.Errorf("代理地址格式无效，示例 http://127.0.0.1:7890")
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "socks5", "socks5h", "socks":
	default:
		return fmt.Errorf("仅支持 http / https / socks5 代理")
	}
	if u.Port() == "" && !strings.Contains(u.Host, ":") {
		return fmt.Errorf("代理地址请包含端口，示例 socks5://127.0.0.1:7890")
	}
	return nil
}

func UsingProxy() bool {
	_, using := EffectiveProxy(Current())
	return using
}

func EffectiveProxy(s Settings) (label string, using bool) {
	if !s.Enabled || s.Mode == ModeDirect {
		return "直连", false
	}
	if s.Mode == ModeCustom {
		if s.ProxyURL == "" {
			return "直连", false
		}
		return maskProxyURL(s.ProxyURL), true
	}
	sys := systemProxyURL()
	if sys != "" {
		return maskProxyURL(sys), true
	}
	if pac := systemPACURL(); pac != "" {
		return "系统代理（PAC）", true
	}
	return "系统代理（未检测到）", false
}

func maskProxyURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	if _, ok := u.User.Password(); ok {
		u.User = url.UserPassword(u.User.Username(), "****")
	}
	return u.String()
}
