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

const ownedQueryTTL = 24 * time.Hour

type ownedQueryFile struct {
	Version int                      `json:"version"`
	Items   map[string]ownedQueryRec `json:"items"`
}

type ownedQueryRec struct {
	SteamID string                 `json:"steamId"`
	At      string                 `json:"at"`
	Result  models.OwnedGamesResult `json:"result"`
}

var ownedQueryMu sync.Mutex

func ownedQueryPath() string {
	return filepath.Join(settings.ConfigDir(), "owned_query.json")
}

func emptyOwnedQueryFile() ownedQueryFile {
	return ownedQueryFile{Version: 1, Items: map[string]ownedQueryRec{}}
}

func loadOwnedQueryLocked() ownedQueryFile {
	raw, err := os.ReadFile(ownedQueryPath())
	if err != nil {
		return emptyOwnedQueryFile()
	}
	var d ownedQueryFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return emptyOwnedQueryFile()
	}
	d.Version = 1
	return d
}

func saveOwnedQueryLocked(d ownedQueryFile) {
	d.Version = 1
	if d.Items == nil {
		d.Items = map[string]ownedQueryRec{}
	}
	now := time.Now()
	for k, rec := range d.Items {
		at, err := parseOwnedAt(rec.At)
		if err != nil || now.Sub(at) > ownedQueryTTL {
			delete(d.Items, k)
		}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(ownedQueryPath(), raw, 0o600)
}

func persistOwnedQuery(steamID string, result models.OwnedGamesResult) {
	if steamID == "" {
		return
	}
	ownedQueryMu.Lock()
	defer ownedQueryMu.Unlock()
	d := loadOwnedQueryLocked()
	d.Items[steamID] = ownedQueryRec{
		SteamID: steamID,
		At:      time.Now().UTC().Format(time.RFC3339),
		Result:  result,
	}
	saveOwnedQueryLocked(d)
}

func peekOwnedQuery(steamID string) (models.OwnedGamesResult, bool) {
	if steamID == "" {
		return models.OwnedGamesResult{}, false
	}
	ownedQueryMu.Lock()
	defer ownedQueryMu.Unlock()
	d := loadOwnedQueryLocked()
	rec, ok := d.Items[steamID]
	if !ok {
		return models.OwnedGamesResult{}, false
	}
	at, err := parseOwnedAt(rec.At)
	if err != nil || time.Since(at) > ownedQueryTTL {
		return models.OwnedGamesResult{}, false
	}
	return rec.Result, true
}

func parseOwnedAt(at string) (time.Time, error) {
	ts, err := time.Parse(time.RFC3339Nano, at)
	if err == nil {
		return ts, nil
	}
	return time.Parse(time.RFC3339, at)
}

func (c *Client) SeedOwnedQueryCache(steamID, dataJSON, at string) error {
	if err := ValidateSteamID(steamID); err != nil {
		return err
	}
	var result models.OwnedGamesResult
	if err := json.Unmarshal([]byte(dataJSON), &result); err != nil {
		return err
	}
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
	}
	ts, err := parseOwnedAt(at)
	if err != nil || time.Since(ts) > ownedQueryTTL {
		return nil
	}
	at = ts.UTC().Format(time.RFC3339)
	ownedQueryMu.Lock()
	defer ownedQueryMu.Unlock()
	d := loadOwnedQueryLocked()
	d.Items[steamID] = ownedQueryRec{SteamID: steamID, At: at, Result: result}
	saveOwnedQueryLocked(d)
	return nil
}

func clearOwnedQueryFile() int {
	ownedQueryMu.Lock()
	defer ownedQueryMu.Unlock()
	d := loadOwnedQueryLocked()
	n := len(d.Items)
	saveOwnedQueryLocked(emptyOwnedQueryFile())
	return n
}

func countOwnedQueryFile() int {
	ownedQueryMu.Lock()
	defer ownedQueryMu.Unlock()
	return len(loadOwnedQueryLocked().Items)
}
