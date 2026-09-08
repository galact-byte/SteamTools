package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/fx"
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	browseFeaturedURL  = "https://store.steampowered.com/api/featuredcategories"
	browseSearchURL    = "https://store.steampowered.com/search/results/"
	browseDetailsURL   = "https://store.steampowered.com/api/appdetails"
	browseAdultReferer = "https://store.steampowered.com/adultonly/"
	browseAdultDescID  = "3"
	browseMatureCookie = "wants_mature_content=1; lastagecheckage=1-January-1990; birthtime=631152000; mature_content=1"
	browseKindGap      = 1200 * time.Millisecond
	browsePageSize     = 25
)

var (
	browsePaceMu   sync.Mutex
	browsePaceLast = map[string]time.Time{}
	browseCapRe    = regexp.MustCompile(`(?i)<img[^>]+src="([^"]+)"`)
	browsePctRe    = regexp.MustCompile(`discount_pct[^>]*>\s*(-?\d+)\s*%`)
	browseFinalRe  = regexp.MustCompile(`discount_final_price[^>]*>([^<]+)`)
	browseOrigRe   = regexp.MustCompile(`discount_original_price[^>]*>([^<]+)`)
	browseTitleRe  = regexp.MustCompile(`(?s)class="title">([^<]+)</span>`)
	browseAppRe    = regexp.MustCompile(`data-ds-appid="(\d+)"`)
)

func waitBrowseKind(kind string) {
	browsePaceMu.Lock()
	wait := browseKindGap - time.Since(browsePaceLast[kind])
	browsePaceMu.Unlock()
	if wait > 0 {
		time.Sleep(wait)
	}
	browsePaceMu.Lock()
	browsePaceLast[kind] = time.Now()
	browsePaceMu.Unlock()
}

func browseCC(cc string) string {
	return settings.StoreCC(cc)
}

func browseLang(lang string) string {
	if strings.EqualFold(strings.TrimSpace(lang), "english") {
		return "english"
	}
	return "schinese"
}

func browseNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func featuredCacheKey(cc, lang string) string {
	return browseCC(cc) + "|" + browseLang(lang)
}

func searchCacheKey(q models.StoreBrowseQuery) string {
	return strings.Join([]string{
		browseCC(q.CC), browseLang(q.Lang), strings.TrimSpace(q.Term),
		normalizeTagIDs(q.TagIDs), strconv.Itoa(q.Start),
		normalizeCategory1(q.Category1), strings.TrimSpace(q.MaxPrice),
		boolFlag(q.Specials), strings.TrimSpace(q.Filter),
		boolFlag(q.AdultOnly), boolFlag(q.ChineseOnly),
	}, "|")
}

func boolFlag(v bool) string {
	if v {
		return "1"
	}
	return "0"
}

func normalizeCategory1(s string) string {
	ids := parseTagIDList(s)
	if len(ids) == 0 {
		return "998"
	}
	parts := make([]string, len(ids))
	for i, n := range ids {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

func parseTagIDList(s string) []int {
	seen := map[int]struct{}{}
	var ids []int
	for _, p := range strings.Split(s, ",") {
		n, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || n <= 0 {
			continue
		}
		if _, ok := seen[n]; ok {
			continue
		}
		seen[n] = struct{}{}
		ids = append(ids, n)
	}
	sort.Ints(ids)
	return ids
}

func normalizeTagIDs(s string) string {
	ids := parseTagIDList(s)
	parts := make([]string, len(ids))
	for i, n := range ids {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ",")
}

func detailCacheKey(appID int, cc, lang string) string {
	return strconv.Itoa(appID) + "|" + browseCC(cc) + "|" + browseLang(lang)
}

func stampFeatured(r models.StoreBrowseFeaturedResult, at time.Time, fromCache bool) models.StoreBrowseFeaturedResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > browseCacheTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func stampSearch(r models.StoreBrowseSearchResult, at time.Time, fromCache bool) models.StoreBrowseSearchResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > browseCacheTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekStoreBrowseFeatured(cc, lang string) models.StoreBrowseFeaturedResult {
	cached, at, ok := loadFeaturedCache(featuredCacheKey(cc, lang))
	if !ok {
		return models.StoreBrowseFeaturedResult{}
	}
	return stampFeatured(cached, at, true)
}

func (c *Client) GetStoreBrowseFeatured(cc, lang string) (models.StoreBrowseFeaturedResult, error) {
	key := featuredCacheKey(cc, lang)
	cached, at, has := loadFeaturedCache(key)
	if has && time.Since(at) <= browseCacheTTL {
		return stampFeatured(cached, at, true), nil
	}
	result, err := c.fetchBrowseFeatured(cc, lang)
	if err != nil {
		if has {
			out := stampFeatured(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.StoreBrowseFeaturedResult{}, ErrBrowseUnavailable
	}
	saveFeaturedCache(key, result)
	return result, nil
}

func (c *Client) fetchBrowseFeatured(cc, lang string) (models.StoreBrowseFeaturedResult, error) {
	waitBrowseKind("featured")
	params := url.Values{}
	params.Set("cc", browseCC(cc))
	params.Set("l", browseLang(lang))
	body, status, err := c.getJSONWithUA(browseFeaturedURL, params, storeBrowserUA, true)
	if err != nil && status == 0 {
		return models.StoreBrowseFeaturedResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.StoreBrowseFeaturedResult{}, err
	}
	var parsed map[string]json.RawMessage
	if json.Unmarshal(body, &parsed) != nil {
		return models.StoreBrowseFeaturedResult{}, fmt.Errorf("parse")
	}
	out := models.StoreBrowseFeaturedResult{
		Specials:    parseBrowseCategory(parsed["specials"]),
		TopSellers:  parseBrowseCategory(parsed["top_sellers"]),
		NewReleases: parseBrowseCategory(parsed["new_releases"]),
		ComingSoon:  parseBrowseCategory(parsed["coming_soon"]),
		CachedAt:    browseNow(),
	}
	n := len(out.Specials) + len(out.TopSellers) + len(out.NewReleases) + len(out.ComingSoon)
	if n == 0 {
		return models.StoreBrowseFeaturedResult{}, fmt.Errorf("empty")
	}
	return out, nil
}

func (c *Client) SearchStoreBrowse(q models.StoreBrowseQuery) (models.StoreBrowseSearchResult, error) {
	if q.Start < 0 {
		q.Start = 0
	}
	key := searchCacheKey(q)
	loadFn, saveFn := loadSearchCache, saveSearchCache
	if q.AdultOnly {
		loadFn, saveFn = loadAdultSearchCache, saveAdultSearchCache
	}
	cached, at, has := loadFn(key)
	if !q.Force && has && time.Since(at) <= browseCacheTTL {
		return stampSearch(cached, at, true), nil
	}
	result, err := c.fetchBrowseSearch(q)
	if err != nil {
		if has {
			out := stampSearch(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.StoreBrowseSearchResult{}, ErrBrowseUnavailable
	}
	saveFn(key, result)
	return result, nil
}

func (c *Client) fetchBrowseSearch(q models.StoreBrowseQuery) (models.StoreBrowseSearchResult, error) {
	waitBrowseKind("search")
	cc := browseCC(q.CC)
	params := url.Values{}
	params.Set("term", strings.TrimSpace(q.Term))
	params.Set("cc", cc)
	params.Set("l", browseLang(q.Lang))
	params.Set("json", "1")
	params.Set("infinite", "1")
	params.Set("start", strconv.Itoa(q.Start))
	params.Set("count", strconv.Itoa(browsePageSize))
	params.Set("category1", normalizeCategory1(q.Category1))
	params.Set("ndl", "1")
	if tags := normalizeTagIDs(q.TagIDs); tags != "" {
		params.Set("tags", tags)
	}
	if maxp := strings.TrimSpace(q.MaxPrice); maxp != "" {
		params.Set("maxprice", maxp)
	}
	if q.Specials {
		params.Set("specials", "1")
	}
	if f := strings.TrimSpace(q.Filter); f != "" {
		params.Set("filter", f)
	}
	if q.ChineseOnly {
		params.Add("supportedlang", "schinese")
		params.Add("supportedlang", "tchinese")
	}
	var extra http.Header
	if q.AdultOnly {
		params.Set("ignore_preferences", "1")
		params.Set("hide_adult_content_violence", "0")
		params.Set("hide_adult_content_sex", "0")
		params.Add("descids[]", browseAdultDescID)
		extra = http.Header{}
		extra.Set("Cookie", browseMatureCookie)
		extra.Set("Referer", browseAdultReferer)
	}
	body, status, err := c.getJSONExtra(context.Background(), browseSearchURL, params, storeBrowserUA, true, extra)
	if err != nil && status == 0 {
		return models.StoreBrowseSearchResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.StoreBrowseSearchResult{}, err
	}
	var parsed struct {
		Success     int    `json:"success"`
		ResultsHTML string `json:"results_html"`
		TotalCount  int    `json:"total_count"`
		Start       int    `json:"start"`
	}
	if json.Unmarshal(body, &parsed) != nil {
		return models.StoreBrowseSearchResult{}, fmt.Errorf("parse")
	}
	items := parseBrowseSearchHTML(parsed.ResultsHTML, fx.CurrencyForRegion(cc))
	if len(items) == 0 && parsed.TotalCount == 0 {
		return models.StoreBrowseSearchResult{Items: []models.StoreBrowseItem{}, CachedAt: browseNow()}, nil
	}
	return models.StoreBrowseSearchResult{
		Items: items, Total: parsed.TotalCount, Start: q.Start, CachedAt: browseNow(),
	}, nil
}

func (c *Client) GetStoreBrowseDetails(appID int, cc, lang string) (models.StoreBrowseDetailResult, error) {
	if appID <= 0 {
		return models.StoreBrowseDetailResult{}, ErrInvalidAppID
	}
	key := detailCacheKey(appID, cc, lang)
	cached, at, has := loadDetailCache(key)
	if has && time.Since(at) <= browseCacheTTL {
		cached.FromCache = true
		return cached, nil
	}
	result, err := c.fetchBrowseDetails(appID, cc, lang)
	if err != nil {
		if has {
			cached.FromCache = true
			cached.Warning = "网络不可用，已显示过期缓存"
			return cached, nil
		}
		return models.StoreBrowseDetailResult{}, ErrBrowseUnavailable
	}
	saveDetailCache(key, result)
	return result, nil
}

func (c *Client) fetchBrowseDetails(appID int, cc, lang string) (models.StoreBrowseDetailResult, error) {
	waitBrowseKind("details")
	params := url.Values{}
	params.Set("appids", strconv.Itoa(appID))
	params.Set("cc", browseCC(cc))
	params.Set("l", browseLang(lang))
	extra := http.Header{}
	extra.Set("Cookie", browseMatureCookie)
	body, status, err := c.getJSONExtra(context.Background(), browseDetailsURL, params, storeBrowserUA, true, extra)
	if err != nil && status == 0 {
		return models.StoreBrowseDetailResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.StoreBrowseDetailResult{}, err
	}
	item, ok := parseBrowseDetailBody(body, appID)
	if !ok {
		return models.StoreBrowseDetailResult{}, fmt.Errorf("parse")
	}
	return item, nil
}
