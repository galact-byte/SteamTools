package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/credential"

	"github.com/google/uuid"
)

type Account struct {
	ID                string `json:"id"`
	Label             string `json:"label"`
	SteamID           string `json:"steamId"`
	WebKeyCipher string `json:"webKeyCipher"`
	Region       string `json:"region"`
	UpdatedAt         string `json:"updatedAt"`
	Level             int    `json:"level,omitempty"`
	GameCount         int    `json:"gameCount,omitempty"`
	CachedAt          string `json:"cachedAt,omitempty"`
	SteamName         string `json:"steamName,omitempty"`
}

type Config struct {
	Version         int       `json:"version"`
	ActiveAccountID string    `json:"activeAccountId"`
	Accounts        []Account `json:"accounts"`
	// GlobalWebKeyCipher 是全局 Web API Key。Key 只是 API 调用凭证而非身份凭证，
	// 任一有效 key 都能查询任意公开 SteamID，因此没有必要每个账号各存一份。
	// 账号级 WebKeyCipher 保留为可选覆盖。
	GlobalWebKeyCipher string `json:"globalWebKeyCipher,omitempty"`
}

type legacySettings struct {
	SteamID      string `json:"steamId"`
	WebKeyCipher string `json:"webKeyCipher"`
}

var (
	mu         sync.Mutex
	configPath string
	legacyPath string
)

func init() {
	base, err := os.UserConfigDir()
	if err != nil {
		base, _ = os.UserHomeDir()
	}
	dir := filepath.Join(base, "SteamTools")
	configPath = filepath.Join(dir, "accounts.json")
	legacyPath = filepath.Join(dir, "settings.json")
}

func ConfigDir() string {
	return filepath.Dir(configPath)
}

var ErrAccountNotFound = errors.New("账号不存在")
var ErrNoAccounts = errors.New("请先添加账号")
var ErrNoWebKey = errors.New("请先填写 Web API Key")

func Load() (Config, error) {
	mu.Lock()
	defer mu.Unlock()
	return loadLocked()
}

func loadLocked() (Config, error) {
	if _, err := os.Stat(configPath); err == nil {
		data, err := os.ReadFile(configPath)
		if err != nil {
			return Config{}, err
		}
		var c Config
		if err := json.Unmarshal(data, &c); err != nil {
			return Config{}, err
		}
		if promoteGlobalKey(&c) {
			_ = saveLocked(c)
		}
		return c, nil
	}
	return migrateLegacyLocked()
}

func migrateLegacyLocked() (Config, error) {
	data, err := os.ReadFile(legacyPath)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{Version: 1}, nil
		}
		return Config{}, err
	}
	var legacy legacySettings
	if err := json.Unmarshal(data, &legacy); err != nil {
		return Config{Version: 1}, nil
	}
	if legacy.SteamID == "" {
		return Config{Version: 1}, nil
	}
	acc := Account{
		ID:           uuid.NewString(),
		Label:        "默认账号",
		SteamID:      legacy.SteamID,
		WebKeyCipher: legacy.WebKeyCipher,
		UpdatedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	c := Config{Version: 1, ActiveAccountID: acc.ID, Accounts: []Account{acc}}
	_ = saveLocked(c)
	return c, nil
}

func Save(c Config) error {
	mu.Lock()
	defer mu.Unlock()
	return saveLocked(c)
}

func saveLocked(c Config) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath, data, 0o600)
}

func ActiveAccount(c Config) (Account, error) {
	if len(c.Accounts) == 0 {
		return Account{}, ErrNoAccounts
	}
	for _, a := range c.Accounts {
		if a.ID == c.ActiveAccountID {
			return a, nil
		}
	}
	return c.Accounts[0], nil
}

// promoteGlobalKey 处理旧配置升级：全局 key 为空时，把已有账号的 key 提升为全局，
// 让升级后的用户新增账号时无需重复填写。账号自身的 key 保持不变，避免功能中断。
// 返回是否发生了变更。
func promoteGlobalKey(c *Config) bool {
	if c.GlobalWebKeyCipher != "" {
		return false
	}
	// 优先取活动账号的 key，其次取第一个有 key 的账号
	if acc, _, ok := FindAccount(*c, c.ActiveAccountID); ok && acc.WebKeyCipher != "" {
		c.GlobalWebKeyCipher = acc.WebKeyCipher
		return true
	}
	for _, acc := range c.Accounts {
		if acc.WebKeyCipher != "" {
			c.GlobalWebKeyCipher = acc.WebKeyCipher
			return true
		}
	}
	return false
}

func GetWebKey(acc Account) (string, error) {
	return credential.Unprotect(acc.WebKeyCipher)
}

// ResolveWebKey 返回该账号实际生效的 Web API Key：账号级覆盖优先，否则用全局 key。
func ResolveWebKey(c Config, acc Account) (string, error) {
	if acc.WebKeyCipher != "" {
		return credential.Unprotect(acc.WebKeyCipher)
	}
	if c.GlobalWebKeyCipher != "" {
		return credential.Unprotect(c.GlobalWebKeyCipher)
	}
	return "", ErrNoWebKey
}

// HasWebKey 判断该账号是否有可用的 key（不解密，供列表展示等场景使用）。
func HasWebKey(c Config, acc Account) bool {
	return acc.WebKeyCipher != "" || c.GlobalWebKeyCipher != ""
}

func GlobalWebKey(c Config) (string, error) {
	if c.GlobalWebKeyCipher == "" {
		return "", nil
	}
	return credential.Unprotect(c.GlobalWebKeyCipher)
}

// SetGlobalWebKey 设置全局 key；传入空白串表示清除。
func SetGlobalWebKey(c *Config, webKey string) error {
	webKey = strings.TrimSpace(webKey)
	if webKey == "" {
		c.GlobalWebKeyCipher = ""
		return nil
	}
	cipher, err := credential.Protect(webKey)
	if err != nil {
		return err
	}
	c.GlobalWebKeyCipher = cipher
	return nil
}

func SetWebKey(acc *Account, webKey string) error {
	cipher, err := credential.Protect(webKey)
	if err != nil {
		return err
	}
	acc.WebKeyCipher = cipher
	return nil
}

func FindAccount(c Config, id string) (Account, int, bool) {
	for i, a := range c.Accounts {
		if a.ID == id {
			return a, i, true
		}
	}
	return Account{}, -1, false
}
