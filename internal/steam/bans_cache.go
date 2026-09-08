package steam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const bansCacheTTL = time.Hour

type bansFile struct {
	Version int                     `json:"version"`
	Items   map[string]bansCacheRec `json:"items"`
}

type bansCacheRec struct {
	SteamID string            `json:"steamId"`
	Result  models.BansResult `json:"result"`
	At      string            `json:"at"`
}

var bansFileMu sync.Mutex

func bansCachePath() string {
	return filepath.Join(settings.ConfigDir(), "player_bans.json")
}

func emptyBansFile() bansFile {
	return bansFile{Version: 1, Items: map[string]bansCacheRec{}}
}

func peekBanCache(steamID string) (models.BansResult, bool) {
	bansFileMu.Lock()
	defer bansFileMu.Unlock()
	d := loadBansFileLocked()
	rec, ok := d.Items[steamID]
	if !ok {
		return models.BansResult{}, false
	}
	at, err := time.Parse(time.RFC3339, rec.At)
	if err != nil || time.Since(at) > bansCacheTTL {
		return models.BansResult{}, false
	}
	out := rec.Result
	out.FromCache = true
	return out, true
}

func persistBanCache(steamID string, result models.BansResult) {
	if steamID == "" || result.Ban.SteamID == "" {
		return
	}
	bansFileMu.Lock()
	defer bansFileMu.Unlock()
	d := loadBansFileLocked()
	now := time.Now()
	for k, rec := range d.Items {
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > bansCacheTTL {
			delete(d.Items, k)
		}
	}
	stored := result
	stored.FromCache = false
	d.Items[steamID] = bansCacheRec{
		SteamID: steamID,
		Result:  stored,
		At:      now.UTC().Format(time.RFC3339),
	}
	saveBansFileLocked(d)
}

func loadBansFileLocked() bansFile {
	raw, err := os.ReadFile(bansCachePath())
	if err != nil {
		return emptyBansFile()
	}
	var d bansFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return emptyBansFile()
	}
	d.Version = 1
	return d
}

func saveBansFileLocked(d bansFile) {
	d.Version = 1
	if d.Items == nil {
		d.Items = map[string]bansCacheRec{}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(bansCachePath(), raw, 0o600)
}
