package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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

func GetWebKey(acc Account) (string, error) {
	return credential.Unprotect(acc.WebKeyCipher)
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
