package steam

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	browseTagsURL = "https://store.steampowered.com/tagdata/populartags/"
	tagListTTL    = 7 * 24 * time.Hour
)

type rawPopularTag struct {
	TagID int    `json:"tagid"`
	Name  string `json:"name"`
}

type tagListCacheFile struct {
	Version int                             `json:"version"`
	At      string                          `json:"at"`
	Result  models.StoreBrowseTagListResult `json:"result"`
}

var tagListFileMu sync.Mutex

func tagListCachePath() string {
	return filepath.Join(settings.ConfigDir(), "store_browse_tags.json")
}

func stampTags(r models.StoreBrowseTagListResult, at time.Time, fromCache bool) models.StoreBrowseTagListResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > tagListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekStoreBrowseTags() models.StoreBrowseTagListResult {
	cached, at, ok := loadTagListCache()
	if !ok {
		return models.StoreBrowseTagListResult{}
	}
	return stampTags(cached, at, true)
}

func (c *Client) GetStoreBrowseTags() (models.StoreBrowseTagListResult, error) {
	cached, at, has := loadTagListCache()
	if has && time.Since(at) <= tagListTTL {
		return stampTags(cached, at, true), nil
	}
	result, err := c.fetchBrowseTagList()
	if err != nil {
		if has {
			out := stampTags(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.StoreBrowseTagListResult{}, ErrBrowseUnavailable
	}
	saveTagListCache(result)
	return result, nil
}

func (c *Client) fetchBrowseTagList() (models.StoreBrowseTagListResult, error) {
	zh, err := c.fetchPopularTags("schinese")
	if err != nil {
		return models.StoreBrowseTagListResult{}, err
	}
	en, _ := c.fetchPopularTags("english")
	tags := mergeBrowseTags(zh, en)
	if len(tags) == 0 {
		return models.StoreBrowseTagListResult{}, fmt.Errorf("empty")
	}
	return models.StoreBrowseTagListResult{Tags: tags, CachedAt: browseNow()}, nil
}

func (c *Client) fetchPopularTags(lang string) ([]rawPopularTag, error) {
	waitBrowseKind("tags")
	body, status, err := c.getJSONWithUA(browseTagsURL+browseLang(lang), nil, storeBrowserUA, true)
	if err != nil && status == 0 {
		return nil, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, err
	}
	return parsePopularTags(body)
}

func parsePopularTags(body []byte) ([]rawPopularTag, error) {
	var list []rawPopularTag
	if json.Unmarshal(body, &list) != nil {
		return nil, fmt.Errorf("parse")
	}
	return list, nil
}

func mergeBrowseTags(zh, en []rawPopularTag) []models.StoreBrowseTag {
	m := map[int]models.StoreBrowseTag{}
	putPopularTags(m, zh, true)
	putPopularTags(m, en, false)
	return tagMapValues(m)
}

func putPopularTags(m map[int]models.StoreBrowseTag, list []rawPopularTag, zh bool) {
	for _, t := range list {
		name := strings.TrimSpace(t.Name)
		if t.TagID <= 0 || name == "" {
			continue
		}
		cur := m[t.TagID]
		cur.ID = t.TagID
		if zh {
			cur.Name = name
		} else {
			cur.NameEn = name
		}
		m[t.TagID] = cur
	}
}

func tagMapValues(m map[int]models.StoreBrowseTag) []models.StoreBrowseTag {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	out := make([]models.StoreBrowseTag, 0, len(ids))
	for _, id := range ids {
		out = append(out, m[id])
	}
	return out
}

func loadTagListCache() (models.StoreBrowseTagListResult, time.Time, bool) {
	tagListFileMu.Lock()
	defer tagListFileMu.Unlock()
	raw, err := os.ReadFile(tagListCachePath())
	if err != nil {
		return models.StoreBrowseTagListResult{}, time.Time{}, false
	}
	var d tagListCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Result.Tags) == 0 {
		return models.StoreBrowseTagListResult{}, time.Time{}, false
	}
	at, ok := browseAge(d.At)
	if !ok {
		return models.StoreBrowseTagListResult{}, time.Time{}, false
	}
	return d.Result, at, true
}

func saveTagListCache(result models.StoreBrowseTagListResult) {
	tagListFileMu.Lock()
	defer tagListFileMu.Unlock()
	if err := os.MkdirAll(settings.ConfigDir(), 0o755); err != nil {
		return
	}
	d := tagListCacheFile{Version: 1, At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(tagListCachePath(), raw, 0o600)
}
