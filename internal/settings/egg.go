package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"SteamTools/internal/models"
)

type eggFile struct {
	Version    int  `json:"version"`
	ShowLabNav bool `json:"showLabNav"`
}

var eggMu sync.Mutex

func eggPath() string {
	return filepath.Join(ConfigDir(), "egg.json")
}

func LoadEgg() models.EggSettings {
	eggMu.Lock()
	defer eggMu.Unlock()
	raw, err := os.ReadFile(eggPath())
	if err != nil {
		return models.EggSettings{}
	}
	var f eggFile
	if json.Unmarshal(raw, &f) != nil {
		return models.EggSettings{}
	}
	return models.EggSettings{ShowLabNav: f.ShowLabNav, Found: true}
}

func SaveEgg(showLabNav bool) error {
	eggMu.Lock()
	defer eggMu.Unlock()
	if err := os.MkdirAll(ConfigDir(), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(eggFile{Version: 1, ShowLabNav: showLabNav}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(eggPath(), raw, 0o600)
}
