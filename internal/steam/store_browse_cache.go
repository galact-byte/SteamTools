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

const browseCacheTTL = 30 * time.Minute

type browseCacheFile struct {
	Version  int                             `json:"version"`
	Featured map[string]browseFeaturedCache  `json:"featured"`
	Search   map[string]browseSearchCache    `json:"search"`
	Details  map[string]browseDetailCache    `json:"details"`
}

type browseFeaturedCache struct {
	At     string                           `json:"at"`
	Result models.StoreBrowseFeaturedResult `json:"result"`
}

type browseSearchCache struct {
	At     string                         `json:"at"`
	Result models.StoreBrowseSearchResult `json:"result"`
}

type browseDetailCache struct {
	At     string                         `json:"at"`
	Result models.StoreBrowseDetailResult `json:"result"`
}

var browseFileMu sync.Mutex

func browseCachePath() string {
	return filepath.Join(settings.ConfigDir(), "store_browse.json")
}

func loadBrowseFile() browseCacheFile {
	d := browseCacheFile{
		Version:  1,
		Featured: map[string]browseFeaturedCache{},
		Search:   map[string]browseSearchCache{},
		Details:  map[string]browseDetailCache{},
	}
	raw, err := os.ReadFile(browseCachePath())
	if err != nil {
		return d
	}
	_ = json.Unmarshal(raw, &d)
	if d.Featured == nil {
		d.Featured = map[string]browseFeaturedCache{}
	}
	if d.Search == nil {
		d.Search = map[string]browseSearchCache{}
	}
	if d.Details == nil {
		d.Details = map[string]browseDetailCache{}
	}
	return d
}

func saveBrowseFile(d browseCacheFile) {
	d.Version = 1
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(browseCachePath(), raw, 0o600)
}

func browseAge(at string) (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func loadFeaturedCache(key string) (models.StoreBrowseFeaturedResult, time.Time, bool) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	rec, ok := loadBrowseFile().Featured[key]
	if !ok || rec.At == "" {
		return models.StoreBrowseFeaturedResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.StoreBrowseFeaturedResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveFeaturedCache(key string, result models.StoreBrowseFeaturedResult) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	d := loadBrowseFile()
	d.Featured[key] = browseFeaturedCache{At: result.CachedAt, Result: result}
	saveBrowseFile(d)
}

func loadSearchCache(key string) (models.StoreBrowseSearchResult, time.Time, bool) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	rec, ok := loadBrowseFile().Search[key]
	if !ok || rec.At == "" {
		return models.StoreBrowseSearchResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.StoreBrowseSearchResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveSearchCache(key string, result models.StoreBrowseSearchResult) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	d := loadBrowseFile()
	d.Search[key] = browseSearchCache{At: result.CachedAt, Result: result}
	saveBrowseFile(d)
}

type adultCacheFile struct {
	Version int                          `json:"version"`
	Search  map[string]browseSearchCache `json:"search"`
}

func adultCachePath() string {
	return filepath.Join(settings.ConfigDir(), "store_adult.json")
}

func loadAdultFile() adultCacheFile {
	d := adultCacheFile{Version: 1, Search: map[string]browseSearchCache{}}
	raw, err := os.ReadFile(adultCachePath())
	if err != nil {
		return d
	}
	_ = json.Unmarshal(raw, &d)
	if d.Search == nil {
		d.Search = map[string]browseSearchCache{}
	}
	return d
}

func saveAdultFile(d adultCacheFile) {
	d.Version = 1
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(adultCachePath(), raw, 0o600)
}

func loadAdultSearchCache(key string) (models.StoreBrowseSearchResult, time.Time, bool) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	rec, ok := loadAdultFile().Search[key]
	if !ok || rec.At == "" {
		return models.StoreBrowseSearchResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.StoreBrowseSearchResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveAdultSearchCache(key string, result models.StoreBrowseSearchResult) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	d := loadAdultFile()
	d.Search[key] = browseSearchCache{At: result.CachedAt, Result: result}
	saveAdultFile(d)
}

func loadDetailCache(key string) (models.StoreBrowseDetailResult, time.Time, bool) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	rec, ok := loadBrowseFile().Details[key]
	if !ok || rec.At == "" {
		return models.StoreBrowseDetailResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.StoreBrowseDetailResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveDetailCache(key string, result models.StoreBrowseDetailResult) {
	browseFileMu.Lock()
	defer browseFileMu.Unlock()
	d := loadBrowseFile()
	d.Details[key] = browseDetailCache{At: time.Now().UTC().Format(time.RFC3339), Result: result}
	saveBrowseFile(d)
}
