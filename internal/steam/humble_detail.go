package steam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

type humbleDetailCacheFile struct {
	Version int                                    `json:"version"`
	Items   map[string]humbleDetailCacheRec         `json:"items"`
}

type humbleDetailCacheRec struct {
	At     string                           `json:"at"`
	Result models.HumbleBundleDetailResult `json:"result"`
}

var humbleDetailMu sync.Mutex

type hbTierItem struct {
	HumanName   string `json:"human_name"`
	MachineName string `json:"machine_name"`
}

type hbDetailRoot struct {
	BundleData struct {
		MachineName string   `json:"machine_name"`
		PageURL     string   `json:"page_url"`
		TierOrder   []string `json:"tier_order"`
		BasicData   struct {
			HumanName string  `json:"human_name"`
			EndTime   string  `json:"end_time|datetime"`
			MSRP      hbMoney `json:"msrp|money"`
			Cutoff    hbMoney `json:"tpkd_cutoff_price|money"`
		} `json:"basic_data"`
		TierPricing map[string]struct {
			Price hbMoney `json:"price|money"`
		} `json:"tier_pricing_data"`
		TierDisplay map[string]struct {
			Header string   `json:"header"`
			Names  []string `json:"tier_item_machine_names"`
		} `json:"tier_display_data"`
		TierItems map[string]hbTierItem `json:"tier_item_data"`
	} `json:"bundleData"`
}

func humbleDetailPath() string {
	return filepath.Join(settings.ConfigDir(), "humble_bundle_details.json")
}

func (c *Client) PeekHumbleBundleDetail(path string) models.HumbleBundleDetailResult {
	cached, at, ok := loadHumbleDetailCache(path)
	if !ok {
		return models.HumbleBundleDetailResult{}
	}
	return stampHumbleDetail(cached, at, true)
}

func (c *Client) GetHumbleBundleDetail(path string) (models.HumbleBundleDetailResult, error) {
	if !isHumbleGamesPath(path) {
		return models.HumbleBundleDetailResult{}, ErrHumbleUnavailable
	}
	cached, at, has := loadHumbleDetailCache(path)
	if has && time.Since(at) <= humbleListTTL {
		return stampHumbleDetail(cached, at, true), nil
	}
	result, err := c.fetchHumbleDetail(path)
	if err != nil {
		cached, at, ok := loadHumbleDetailCache(path)
		if ok {
			out := stampHumbleDetail(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.HumbleBundleDetailResult{}, ErrHumbleUnavailable
	}
	saveHumbleDetailCache(path, result)
	return result, nil
}

func stampHumbleDetail(r models.HumbleBundleDetailResult, at time.Time, fromCache bool) models.HumbleBundleDetailResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > humbleListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) fetchHumbleDetail(path string) (models.HumbleBundleDetailResult, error) {
	body, err := c.fetchHumbleHTML(path)
	if err != nil {
		return models.HumbleBundleDetailResult{}, err
	}
	raw, err := extractScriptJSON(body, "webpack-bundle-page-data")
	if err != nil {
		return models.HumbleBundleDetailResult{}, err
	}
	item, ok := parseHumbleDetail(raw, path)
	if !ok {
		return models.HumbleBundleDetailResult{}, errHumbleEmpty
	}
	return item, nil
}

func parseHumbleDetail(raw []byte, path string) (models.HumbleBundleDetailResult, bool) {
	var root hbDetailRoot
	if json.Unmarshal(raw, &root) != nil {
		return models.HumbleBundleDetailResult{}, false
	}
	b := root.BundleData
	name := strings.TrimSpace(b.BasicData.HumanName)
	if name == "" {
		return models.HumbleBundleDetailResult{}, false
	}
	urlPath := strings.TrimSpace(b.PageURL)
	if !isHumbleGamesPath(urlPath) {
		urlPath = path
	}
	out := models.HumbleBundleDetailResult{
		MachineName: firstNonEmpty(strings.TrimSpace(b.MachineName), path),
		Name:        name,
		URL:         humbleBaseURL + urlPath,
		Path:        urlPath,
		EndAt:       strings.TrimSpace(b.BasicData.EndTime),
		MSRP:        formatHBMoney(b.BasicData.MSRP),
		MinPrice:    formatHBMoney(b.BasicData.Cutoff),
		Tiers:       buildHumbleTiers(root),
		CachedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	return out, true
}

func buildHumbleTiers(b hbDetailRoot) []models.HumbleBundleTier {
	order := append([]string{}, b.BundleData.TierOrder...)
	sort.SliceStable(order, func(i, j int) bool {
		return b.BundleData.TierPricing[order[i]].Price.Amount < b.BundleData.TierPricing[order[j]].Price.Amount
	})
	seen := map[string]bool{}
	out := make([]models.HumbleBundleTier, 0, len(order))
	for _, id := range order {
		disp := b.BundleData.TierDisplay[id]
		price := b.BundleData.TierPricing[id].Price
		out = append(out, models.HumbleBundleTier{
			ID:       id,
			Header:   stripHumbleHTML(disp.Header),
			Price:    formatHBMoney(price),
			Currency: price.Currency,
			Items:    humbleTierGames(humbleNewNames(disp.Names, seen), b.BundleData.TierItems),
		})
	}
	return out
}

func humbleNewNames(names []string, seen map[string]bool) []string {
	out := make([]string, 0, len(names))
	for _, n := range names {
		if seen[n] {
			continue
		}
		seen[n] = true
		out = append(out, n)
	}
	return out
}

func humbleTierGames(names []string, items map[string]hbTierItem) []models.HumbleBundleGame {
	out := make([]models.HumbleBundleGame, 0, len(names))
	for _, key := range names {
		it, ok := items[key]
		name := strings.TrimSpace(it.HumanName)
		if !ok || name == "" {
			name = key
		}
		out = append(out, models.HumbleBundleGame{Name: name, MachineName: firstNonEmpty(it.MachineName, key)})
	}
	return out
}

func loadHumbleDetailCache(path string) (models.HumbleBundleDetailResult, time.Time, bool) {
	humbleDetailMu.Lock()
	defer humbleDetailMu.Unlock()
	raw, err := os.ReadFile(humbleDetailPath())
	if err != nil {
		return models.HumbleBundleDetailResult{}, time.Time{}, false
	}
	var d humbleDetailCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return models.HumbleBundleDetailResult{}, time.Time{}, false
	}
	rec, ok := d.Items[path]
	if !ok || rec.Result.Name == "" {
		return models.HumbleBundleDetailResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.HumbleBundleDetailResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveHumbleDetailCache(path string, result models.HumbleBundleDetailResult) {
	humbleDetailMu.Lock()
	defer humbleDetailMu.Unlock()
	if err := os.MkdirAll(settings.ConfigDir(), 0o755); err != nil {
		return
	}
	d := humbleDetailCacheFile{Version: 1, Items: map[string]humbleDetailCacheRec{}}
	if raw, err := os.ReadFile(humbleDetailPath()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Items == nil {
		d.Items = map[string]humbleDetailCacheRec{}
	}
	d.Items[path] = humbleDetailCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(humbleDetailPath(), raw, 0o600)
}
