package steam

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	humbleBaseURL = "https://www.humblebundle.com"
	humbleListTTL = 30 * time.Minute
)

type humbleListCacheFile struct {
	Version int                           `json:"version"`
	At      string                        `json:"at"`
	Result  models.HumbleBundleListResult `json:"result"`
}

var humbleListMu sync.Mutex

func humbleListPath() string {
	return filepath.Join(settings.ConfigDir(), "humble_bundles.json")
}

func stampHumbleList(r models.HumbleBundleListResult, at time.Time, fromCache bool) models.HumbleBundleListResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > humbleListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekHumbleBundles() models.HumbleBundleListResult {
	cached, at, ok := loadHumbleListCache()
	if !ok {
		return models.HumbleBundleListResult{}
	}
	return stampHumbleList(cached, at, true)
}

func (c *Client) GetHumbleBundles() (models.HumbleBundleListResult, error) {
	result, err := c.fetchHumbleList()
	if err != nil {
		cached, at, ok := loadHumbleListCache()
		if ok {
			out := stampHumbleList(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.HumbleBundleListResult{}, ErrHumbleUnavailable
	}
	saveHumbleListCache(result)
	return result, nil
}

func (c *Client) fetchHumbleList() (models.HumbleBundleListResult, error) {
	body, err := c.fetchHumbleHTML("/games")
	if err != nil {
		return models.HumbleBundleListResult{}, err
	}
	raw, err := extractScriptJSON(body, "landingPage-json-data")
	if err != nil {
		return models.HumbleBundleListResult{}, err
	}
	items := parseHumbleLanding(raw)
	if len(items) == 0 {
		return models.HumbleBundleListResult{}, errHumbleEmpty
	}
	return models.HumbleBundleListResult{Items: items, CachedAt: time.Now().UTC().Format(time.RFC3339)}, nil
}

func (c *Client) fetchHumbleHTML(path string) ([]byte, error) {
	waitBrowseKind("humble")
	h := http.Header{}
	h.Set("Referer", humbleBaseURL+"/games")
	body, status, err := c.doGETExtra(context.Background(), humbleBaseURL+path, nil, storeBrowserUA, "text/html", true, h)
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrHumbleUnavailable
	}
	return body, nil
}

func loadHumbleListCache() (models.HumbleBundleListResult, time.Time, bool) {
	humbleListMu.Lock()
	defer humbleListMu.Unlock()
	raw, err := os.ReadFile(humbleListPath())
	if err != nil {
		return models.HumbleBundleListResult{}, time.Time{}, false
	}
	var d humbleListCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Result.Items) == 0 {
		return models.HumbleBundleListResult{}, time.Time{}, false
	}
	at, ok := browseAge(d.At)
	if !ok {
		return models.HumbleBundleListResult{}, time.Time{}, false
	}
	return d.Result, at, true
}

func saveHumbleListCache(result models.HumbleBundleListResult) {
	humbleListMu.Lock()
	defer humbleListMu.Unlock()
	if err := os.MkdirAll(settings.ConfigDir(), 0o755); err != nil {
		return
	}
	d := humbleListCacheFile{Version: 1, At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(humbleListPath(), raw, 0o600)
}
