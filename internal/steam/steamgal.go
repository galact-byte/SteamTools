package steam

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	steamGalBaseURL = "https://steamgalgame.com"
	steamGalTTL     = 30 * time.Minute
)

var (
	ErrSteamGalUnavailable = errors.New("SteamGalgame 获取失败，请检查代理或稍后重试")
	errSteamGalEmpty       = errors.New("empty")
	steamGalListMu         sync.Mutex
	steamGalHrefRe         = regexp.MustCompile(`href="https://steamgalgame.com/([A-Za-z0-9_-]+)\.html" title="([^"]+)"`)
	steamGalImgRe          = regexp.MustCompile(`src="(https://[^"]+/steam/apps/\d+/[^"]+)"`)
	steamGalSubRe          = regexp.MustCompile(`mdui-card-primary-subtitle[^"]*">([^<]+)`)
	steamGalTagRe          = regexp.MustCompile(`steamgalgame.com/tag/[^"]+">([^<]+)`)
	steamGalReviewRe       = regexp.MustCompile(`thumb_up</i>([^<]+)`)
	steamGalFinalRe        = regexp.MustCompile(`discount_final_price">([^<]+)`)
	steamGalOrigRe         = regexp.MustCompile(`discount_original_price">([^<]+)`)
	steamGalPctRe          = regexp.MustCompile(`discount_pct">([^<]+)`)
	steamGalPlainRe        = regexp.MustCompile(`game_purchase_price price">([^<]+)`)
	steamGalAppRe          = regexp.MustCompile(`/apps/(\d+)/`)
	steamGalHomePageRe     = regexp.MustCompile(`/page/(\d+)/`)
	steamGalDiscPageRe     = regexp.MustCompile(`/Discount/(\d+)/`)
	steamGalFreePageRe     = regexp.MustCompile(`/Free/(\d+)/`)
	steamGalSlugRe         = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
)

var steamGalBlocked = map[string]bool{
	"about": true, "discount": true, "free": true, "lucky": true, "page": true, "tag": true, "feed": true, "search": true,
}

type steamGalListCacheFile struct {
	Version int                             `json:"version"`
	Pages   map[string]steamGalListCacheRec `json:"pages"`
}

type steamGalListCacheRec struct {
	At     string                    `json:"at"`
	Result models.SteamGalListResult `json:"result"`
}

func steamGalListFile() string {
	return filepath.Join(settings.ConfigDir(), "steam_gal_lists.json")
}

func steamGalKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "discount":
		return "discount"
	case "free":
		return "free"
	default:
		return "home"
	}
}

func steamGalPage(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func steamGalArchive(kind string) string {
	switch steamGalKind(kind) {
	case "discount":
		return "Discount"
	case "free":
		return "Free"
	default:
		return ""
	}
}

func steamGalURL(kind string, page int) string {
	page, arch := steamGalPage(page), steamGalArchive(kind)
	if arch != "" {
		if page == 1 {
			return "/" + arch + "/"
		}
		return "/" + arch + "/" + strconv.Itoa(page) + "/"
	}
	if page == 1 {
		return "/"
	}
	return "/page/" + strconv.Itoa(page) + "/"
}

func (c *Client) PeekSteamGalList(kind string, page int) models.SteamGalListResult {
	cached, at, ok := loadSteamGalListCache(steamGalKind(kind), steamGalPage(page))
	if !ok {
		return models.SteamGalListResult{}
	}
	return stampSteamGalList(cached, at, true)
}

func (c *Client) GetSteamGalList(kind string, page int) (models.SteamGalListResult, error) {
	kind, page = steamGalKind(kind), steamGalPage(page)
	result, err := c.fetchSteamGalList(kind, page)
	if err != nil {
		cached, at, ok := loadSteamGalListCache(kind, page)
		if ok {
			out := stampSteamGalList(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.SteamGalListResult{}, ErrSteamGalUnavailable
	}
	saveSteamGalListCache(kind, page, result)
	return result, nil
}

func stampSteamGalList(r models.SteamGalListResult, at time.Time, fromCache bool) models.SteamGalListResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > steamGalTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) fetchSteamGalList(kind string, page int) (models.SteamGalListResult, error) {
	body, err := c.fetchSteamGalHTML(steamGalURL(kind, page))
	if err != nil {
		return models.SteamGalListResult{}, err
	}
	items := parseSteamGalList(string(body))
	if len(items) == 0 {
		return models.SteamGalListResult{}, errSteamGalEmpty
	}
	pages := steamGalMaxPage(kind, string(body))
	return models.SteamGalListResult{Kind: kind, Page: page, Pages: pages, Items: items, CachedAt: time.Now().UTC().Format(time.RFC3339)}, nil
}

func (c *Client) fetchSteamGalHTML(path string) ([]byte, error) {
	waitBrowseKind("steamgal")
	h := http.Header{}
	h.Set("Referer", steamGalBaseURL+"/")
	body, status, err := c.doGETExtra(context.Background(), steamGalBaseURL+path, nil, storeBrowserUA, "text/html", true, h)
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrSteamGalUnavailable
	}
	return body, nil
}

func parseSteamGalList(body string) []models.SteamGalItem {
	body = steamGalListHTML(body)
	parts := strings.Split(body, `class="mdui-card post-item`)
	out := make([]models.SteamGalItem, 0, len(parts))
	seen := map[string]bool{}
	for _, part := range parts[1:] {
		item, ok := steamGalCard(part)
		if !ok || seen[item.Slug] {
			continue
		}
		seen[item.Slug] = true
		out = append(out, item)
	}
	return out
}

func steamGalCard(part string) (models.SteamGalItem, bool) {
	hm := steamGalHrefRe.FindStringSubmatch(part)
	if len(hm) < 3 || !isSteamGalSlug(hm[1]) {
		return models.SteamGalItem{}, false
	}
	slug, name := hm[1], htmlUnescapeText(hm[2])
	price, orig, disc := steamGalPrices(part)
	return models.SteamGalItem{
		Slug: slug, Name: name, URL: steamGalBaseURL + "/" + slug + ".html",
		Image:  strings.TrimSpace(hikariFirst(steamGalImgRe, part)),
		Blurb:  htmlUnescapeText(hikariFirst(steamGalSubRe, part)),
		Maker:  htmlUnescapeText(hikariFirst(steamGalTagRe, part)),
		Review: strings.TrimSpace(hikariFirst(steamGalReviewRe, part)),
		Price:  price, Original: orig, Discount: disc, AppID: steamGalAppID(slug, part),
	}, true
}

func steamGalListHTML(body string) string {
	for _, mark := range []string{"折扣中的Galgame", `id="comments"`} {
		if i := strings.Index(body, mark); i > 0 {
			body = body[:i]
		}
	}
	return body
}

func steamGalPriceBlock(part string) string {
	i := strings.Index(part, `class="game_purchase_action"`)
	if i < 0 {
		return part
	}
	rest := part[i:]
	if j := strings.Index(rest[1:], `class="game_purchase_action"`); j >= 0 {
		return rest[:j+1]
	}
	return rest
}

func steamGalPrices(part string) (price, orig, disc string) {
	block := steamGalPriceBlock(part)
	price = strings.TrimSpace(hikariFirst(steamGalFinalRe, block))
	orig = strings.TrimSpace(hikariFirst(steamGalOrigRe, block))
	disc = strings.TrimSpace(hikariFirst(steamGalPctRe, block))
	if price == "" {
		price = strings.TrimSpace(hikariFirst(steamGalPlainRe, block))
	}
	return price, orig, disc
}

func steamGalAppID(slug, part string) int {
	if n, err := strconv.Atoi(slug); err == nil && n > 0 {
		return n
	}
	if m := steamGalAppRe.FindStringSubmatch(part); len(m) > 1 {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 0
}

func isSteamGalSlug(slug string) bool {
	return steamGalSlugRe.MatchString(slug) && !steamGalBlocked[strings.ToLower(slug)]
}

func steamGalPagerRe(kind string) *regexp.Regexp {
	switch steamGalKind(kind) {
	case "discount":
		return steamGalDiscPageRe
	case "free":
		return steamGalFreePageRe
	default:
		return steamGalHomePageRe
	}
}

func steamGalMaxPage(kind, body string) int {
	max := 1
	for _, m := range steamGalPagerRe(kind).FindAllStringSubmatch(body, -1) {
		n, _ := strconv.Atoi(m[1])
		if n > max {
			max = n
		}
	}
	return max
}

func htmlUnescapeText(s string) string {
	return stripHikariHTML(s)
}

func steamGalListKey(kind string, page int) string {
	return kind + "|" + strconv.Itoa(page)
}

func loadSteamGalListCache(kind string, page int) (models.SteamGalListResult, time.Time, bool) {
	steamGalListMu.Lock()
	defer steamGalListMu.Unlock()
	raw, err := os.ReadFile(steamGalListFile())
	if err != nil {
		return models.SteamGalListResult{}, time.Time{}, false
	}
	var d steamGalListCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Pages == nil {
		return models.SteamGalListResult{}, time.Time{}, false
	}
	rec, ok := d.Pages[steamGalListKey(kind, page)]
	if !ok || len(rec.Result.Items) == 0 {
		return models.SteamGalListResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.SteamGalListResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveSteamGalListCache(kind string, page int, result models.SteamGalListResult) {
	steamGalListMu.Lock()
	defer steamGalListMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := steamGalListCacheFile{Version: 1, Pages: map[string]steamGalListCacheRec{}}
	if raw, err := os.ReadFile(steamGalListFile()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Pages == nil {
		d.Pages = map[string]steamGalListCacheRec{}
	}
	d.Pages[steamGalListKey(kind, page)] = steamGalListCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(steamGalListFile(), raw, 0o600)
}
