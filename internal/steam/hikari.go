package steam

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	hikariBaseURL = "https://store.hikarifield.co.jp"
	hikariListTTL = 30 * time.Minute
	hikariImgBase = "https://static.hikarifield.co.jp/images/visual/540/"
)

var (
	ErrHikariUnavailable = errors.New("Hikari Field 货架获取失败，请检查代理或稍后重试")
	errHikariEmpty       = errors.New("empty")
	hikariBoxRe          = regexp.MustCompile(`(?s)class="box (hikari-[a-z-]+)[^"]*"[\s\S]*?href="https://store\.hikarifield\.co\.jp/shop/([a-z0-9_]+)"([\s\S]*?)</a>`)
	hikariImgRe          = regexp.MustCompile(`<img class="box-img" src="([^"]+)"`)
	hikariLabelRe        = regexp.MustCompile(`class="shop-label[^"]*">\s*([^<\n]+)`)
	hikariPriceRe        = regexp.MustCompile(`class="shop-price">([^<]+)`)
	hikariSlugRe         = regexp.MustCompile(`^[a-z0-9_]+$`)
	hikariListMu         sync.Mutex
)

type hikariListCacheFile struct {
	Version int                         `json:"version"`
	At      string                      `json:"at"`
	Result  models.HikariShopListResult `json:"result"`
}

func hikariListPath() string {
	return filepath.Join(settings.ConfigDir(), "hikari_shops.json")
}

func stampHikariList(r models.HikariShopListResult, at time.Time, fromCache bool) models.HikariShopListResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > hikariListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekHikariShops() models.HikariShopListResult {
	cached, at, ok := loadHikariListCache()
	if !ok {
		return models.HikariShopListResult{}
	}
	cached.Items = mergeHikariNames(cached.Items)
	return stampHikariList(cached, at, true)
}

func (c *Client) GetHikariShops() (models.HikariShopListResult, error) {
	result, err := c.fetchHikariList()
	if err != nil {
		cached, at, ok := loadHikariListCache()
		if ok {
			out := stampHikariList(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.HikariShopListResult{}, ErrHikariUnavailable
	}
	saveHikariListCache(result)
	return result, nil
}

func (c *Client) fetchHikariList() (models.HikariShopListResult, error) {
	body, err := c.fetchHikariHTML("/shops")
	if err != nil {
		return models.HikariShopListResult{}, err
	}
	items := parseHikariShops(body)
	if len(items) == 0 {
		return models.HikariShopListResult{}, errHikariEmpty
	}
	return models.HikariShopListResult{Items: mergeHikariNames(items), CachedAt: time.Now().UTC().Format(time.RFC3339)}, nil
}

func mergeHikariNames(items []models.HikariShopItem) []models.HikariShopItem {
	m := map[string]string{}
	if old, _, ok := loadHikariListCache(); ok {
		for _, it := range old.Items {
			if it.Name != "" {
				m[it.Slug] = it.Name
			}
		}
	}
	for slug, name := range hikariDetailNames() {
		if name != "" && m[slug] == "" {
			m[slug] = name
		}
	}
	for i, it := range items {
		if it.Name == "" && m[it.Slug] != "" {
			items[i].Name = m[it.Slug]
		}
	}
	return items
}

func (c *Client) fetchHikariHTML(path string) ([]byte, error) {
	waitBrowseKind("hikari")
	h := http.Header{}
	h.Set("Referer", hikariBaseURL+"/shops")
	body, status, err := c.doGETExtra(context.Background(), hikariBaseURL+path, nil, storeBrowserUA, "text/html", true, h)
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrHikariUnavailable
	}
	return body, nil
}

func parseHikariShops(body []byte) []models.HikariShopItem {
	matches := hikariBoxRe.FindAllStringSubmatch(string(body), -1)
	seen := map[string]bool{}
	out := make([]models.HikariShopItem, 0, len(matches))
	for _, m := range matches {
		item, ok := hikariBoxItem(m[1], m[2], m[3])
		if !ok || seen[item.Slug] {
			continue
		}
		seen[item.Slug] = true
		out = append(out, item)
	}
	return out
}

func hikariBoxItem(brand, slug, inner string) (models.HikariShopItem, bool) {
	if !hikariSlugRe.MatchString(slug) {
		return models.HikariShopItem{}, false
	}
	img := strings.TrimSpace(hikariFirst(hikariImgRe, inner))
	if img == "" {
		img = hikariImgBase + slug + ".jpg"
	}
	return models.HikariShopItem{
		Slug: slug, URL: hikariBaseURL + "/shop/" + slug, Image: img,
		Status: strings.TrimSpace(hikariFirst(hikariLabelRe, inner)),
		Price:  strings.TrimSpace(hikariFirst(hikariPriceRe, inner)),
		Brand:  strings.TrimSpace(brand),
	}, true
}

func hikariFirst(re *regexp.Regexp, s string) string {
	m := re.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func loadHikariListCache() (models.HikariShopListResult, time.Time, bool) {
	hikariListMu.Lock()
	defer hikariListMu.Unlock()
	raw, err := os.ReadFile(hikariListPath())
	if err != nil {
		return models.HikariShopListResult{}, time.Time{}, false
	}
	var d hikariListCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Result.Items) == 0 {
		return models.HikariShopListResult{}, time.Time{}, false
	}
	at, ok := browseAge(d.At)
	if !ok {
		return models.HikariShopListResult{}, time.Time{}, false
	}
	return d.Result, at, true
}

func saveHikariListCache(result models.HikariShopListResult) {
	hikariListMu.Lock()
	defer hikariListMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	raw, err := json.Marshal(hikariListCacheFile{Version: 1, At: result.CachedAt, Result: result})
	if err != nil {
		return
	}
	_ = os.WriteFile(hikariListPath(), raw, 0o600)
}
