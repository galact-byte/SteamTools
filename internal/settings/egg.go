package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"SteamTools/internal/models"
)

type eggFile struct {
	Version    int             `json:"version"`
	ShowLabNav bool            `json:"showLabNav"`
	LabNav     map[string]bool `json:"labNav,omitempty"`
	DebugMode  bool            `json:"debugMode"`
}

var eggMu sync.Mutex

func eggPath() string {
	return filepath.Join(ConfigDir(), "egg.json")
}

func labNavOf(f eggFile) map[string]bool {
	m := map[string]bool{}
	for k, v := range f.LabNav {
		m[k] = v
	}
	if len(m) == 0 && f.ShowLabNav {
		m["storebrowse"] = true
	}
	return m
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
	nav := labNavOf(f)
	return models.EggSettings{
		ShowLabNav: nav["storebrowse"],
		LabNav:     nav,
		DebugMode:  f.DebugMode,
		Found:      true,
	}
}

func SaveEgg(s models.EggSettings) error {
	eggMu.Lock()
	defer eggMu.Unlock()
	nav := map[string]bool{}
	for k, v := range s.LabNav {
		nav[k] = v
	}
	if _, ok := nav["storebrowse"]; !ok && s.ShowLabNav {
		nav["storebrowse"] = true
	}
	f := eggFile{
		Version:    2,
		ShowLabNav: nav["storebrowse"],
		LabNav:     nav,
		DebugMode:  s.DebugMode,
	}
	if err := os.MkdirAll(ConfigDir(), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(eggPath(), raw, 0o600)
}
