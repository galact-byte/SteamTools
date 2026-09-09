package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"SteamTools/internal/credential"
)

type steamPyFile struct {
	Version     int    `json:"version"`
	TokenCipher string `json:"tokenCipher"`
}

var (
	steamPyMu   sync.Mutex
	errBadToken = errors.New("token 无效")
)

func steamPyPath() string {
	return filepath.Join(ConfigDir(), "steampy.json")
}

func NormalizeSteamPyToken(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("请填写 SteamPy token")
	}
	if len(s) > 2048 || strings.ContainsAny(s, "\r\n\x00") {
		return "", errBadToken
	}
	return s, nil
}

func HasSteamPyToken() bool {
	tok, err := LoadSteamPyToken()
	return err == nil && tok != ""
}

func LoadSteamPyToken() (string, error) {
	steamPyMu.Lock()
	defer steamPyMu.Unlock()
	raw, err := os.ReadFile(steamPyPath())
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	var d steamPyFile
	if json.Unmarshal(raw, &d) != nil || d.TokenCipher == "" {
		return "", nil
	}
	return credential.Unprotect(d.TokenCipher)
}

func SaveSteamPyToken(plain string) error {
	tok, err := NormalizeSteamPyToken(plain)
	if err != nil {
		return err
	}
	cipher, err := credential.Protect(tok)
	if err != nil {
		return err
	}
	return writeSteamPyFile(steamPyFile{Version: 1, TokenCipher: cipher})
}

func ClearSteamPyToken() error {
	return writeSteamPyFile(steamPyFile{Version: 1})
}

func writeSteamPyFile(d steamPyFile) error {
	steamPyMu.Lock()
	defer steamPyMu.Unlock()
	if err := os.MkdirAll(ConfigDir(), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(steamPyPath(), raw, 0o600)
}
