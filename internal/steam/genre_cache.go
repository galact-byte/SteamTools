package steam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	genreCacheTTL     = 7 * 24 * time.Hour
	genreCacheVersion = 3
)

type genreFile struct {
	Version int                       `json:"version"`
	Items   map[string]cachedGenreRec `json:"items"`
}

type cachedGenreRec struct {
	AppID      int      `json:"appId"`
	Name       string   `json:"name"`
	Tags       []string `json:"tags"`
	Genres     []string `json:"genres,omitempty"`
	UpdateTime int64    `json:"updateTime"`
	At         string   `json:"at,omitempty"`
}

var genreFileMu sync.Mutex

func genreCachePath() string {
	return filepath.Join(settings.ConfigDir(), "app_genres.json")
}

func emptyGenreFile() genreFile {
	return genreFile{Version: genreCacheVersion, Items: map[string]cachedGenreRec{}}
}

func loadGenreFile() genreFile {
	genreFileMu.Lock()
	defer genreFileMu.Unlock()
	return loadGenreFileLocked()
}

func loadGenreFileLocked() genreFile {
	raw, err := os.ReadFile(genreCachePath())
	if err != nil {
		return emptyGenreFile()
	}
	var d genreFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return emptyGenreFile()
	}
	migrated := map[string]cachedGenreRec{}
	now := time.Now()
	for _, rec := range d.Items {
		rec = normalizeGenreRec(rec)
		if rec.AppID <= 0 || len(rec.Tags) == 0 {
			continue
		}
		if now.Sub(recTime(rec)) > genreCacheTTL {
			continue
		}
		migrated[genreKey(rec.AppID)] = rec
	}
	d.Items = migrated
	d.Version = genreCacheVersion
	return d
}

func saveGenreFileLocked(d genreFile) {
	d.Version = genreCacheVersion
	if d.Items == nil {
		d.Items = map[string]cachedGenreRec{}
	}
	now := time.Now()
	for k, rec := range d.Items {
		rec = normalizeGenreRec(rec)
		if rec.AppID <= 0 || len(rec.Tags) == 0 || now.Sub(recTime(rec)) > genreCacheTTL {
			delete(d.Items, k)
			continue
		}
		d.Items[genreKey(rec.AppID)] = rec
		if k != genreKey(rec.AppID) {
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
	_ = os.WriteFile(genreCachePath(), raw, 0o600)
}

func normalizeGenreRec(rec cachedGenreRec) cachedGenreRec {
	if len(rec.Tags) == 0 {
		rec.Tags = rec.Genres
	}
	rec.Genres = nil
	if rec.UpdateTime <= 0 && rec.At != "" {
		if t, err := time.Parse(time.RFC3339, rec.At); err == nil {
			rec.UpdateTime = t.UnixMilli()
		}
	}
	rec.At = ""
	return rec
}

func recTime(rec cachedGenreRec) time.Time {
	ts := rec.UpdateTime
	if ts <= 0 {
		return time.Time{}
	}
	if ts < 1e12 {
		return time.Unix(ts, 0)
	}
	return time.UnixMilli(ts)
}

func recToGenre(rec cachedGenreRec) models.AppGenreItem {
	rec = normalizeGenreRec(rec)
	at := ""
	if t := recTime(rec); !t.IsZero() {
		at = t.UTC().Format(time.RFC3339)
	}
	return models.AppGenreItem{
		AppID:    rec.AppID,
		Name:     rec.Name,
		Genres:   rec.Tags,
		CachedAt: at,
	}
}

func genreToRec(item models.AppGenreItem) cachedGenreRec {
	ts := time.Now().UnixMilli()
	if item.CachedAt != "" {
		if t, err := time.Parse(time.RFC3339, item.CachedAt); err == nil {
			ts = t.UnixMilli()
		}
	}
	return cachedGenreRec{
		AppID:      item.AppID,
		Name:       item.Name,
		Tags:       item.Genres,
		UpdateTime: ts,
	}
}

func genreKey(appID int) string {
	return "tag:" + strconv.Itoa(appID)
}

func lookupGenreRec(items map[string]cachedGenreRec, id int) (cachedGenreRec, bool) {
	if rec, ok := items[genreKey(id)]; ok {
		return rec, true
	}
	if rec, ok := items[strconv.Itoa(id)]; ok {
		return rec, true
	}
	return cachedGenreRec{}, false
}

func (c *Client) hydrateGenreCache(appIDs []int) {
	file := loadGenreFile()
	now := time.Now()
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.genres[id]; ok && !item.Failed && len(item.Genres) > 0 {
			continue
		}
		rec, ok := lookupGenreRec(file.Items, id)
		if !ok {
			continue
		}
		rec = normalizeGenreRec(rec)
		if len(rec.Tags) == 0 || now.Sub(recTime(rec)) > genreCacheTTL {
			continue
		}
		c.genres[id] = recToGenre(rec)
	}
}

func persistGenreItems(items []models.AppGenreItem) {
	if len(items) == 0 {
		return
	}
	genreFileMu.Lock()
	defer genreFileMu.Unlock()
	d := loadGenreFileLocked()
	if d.Items == nil {
		d.Items = map[string]cachedGenreRec{}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		if item.Failed || item.AppID <= 0 || len(item.Genres) == 0 {
			continue
		}
		if item.CachedAt == "" {
			item.CachedAt = now
		}
		d.Items[genreKey(item.AppID)] = genreToRec(item)
	}
	saveGenreFileLocked(d)
}
