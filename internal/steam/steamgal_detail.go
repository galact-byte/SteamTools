package steam

import (
	"encoding/json"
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

var (
	steamGalDetailMu sync.Mutex
	steamGalTitleRe  = regexp.MustCompile(`(?s)<title>\s*([^<]+?)\s*-\s*Steam`)
	steamGalStoreRe  = regexp.MustCompile(`https://store\.steampowered\.com/app/(\d+)`)
	steamGalNameRe   = regexp.MustCompile(`store\.steampowered\.com/app/\d+"[^>]*>([^<]+)`)
)

type steamGalDetailCacheFile struct {
	Version int                               `json:"version"`
	Items   map[string]steamGalDetailCacheRec `json:"items"`
}

type steamGalDetailCacheRec struct {
	At     string                      `json:"at"`
	Result models.SteamGalDetailResult `json:"result"`
}

func steamGalDetailPath() string {
	return filepath.Join(settings.ConfigDir(), "steam_gal_details.json")
}

func (c *Client) PeekSteamGalDetail(slug string) models.SteamGalDetailResult {
	cached, at, ok := loadSteamGalDetailCache(slug)
	if !ok {
		return models.SteamGalDetailResult{}
	}
	return stampSteamGalDetail(cached, at, true)
}

func (c *Client) GetSteamGalDetail(slug string) (models.SteamGalDetailResult, error) {
	if !isSteamGalSlug(slug) {
		return models.SteamGalDetailResult{}, ErrSteamGalUnavailable
	}
	cached, at, has := loadSteamGalDetailCache(slug)
	if has && time.Since(at) <= steamGalTTL {
		return stampSteamGalDetail(cached, at, true), nil
	}
	result, err := c.fetchSteamGalDetail(slug)
	if err != nil {
		return steamGalDetailFallback(cached, at, has)
	}
	saveSteamGalDetailCache(slug, result)
	return result, nil
}

func steamGalDetailFallback(cached models.SteamGalDetailResult, at time.Time, has bool) (models.SteamGalDetailResult, error) {
	if has {
		out := stampSteamGalDetail(cached, at, true)
		out.Warning = "网络不可用，已显示过期缓存"
		return out, nil
	}
	return models.SteamGalDetailResult{}, ErrSteamGalUnavailable
}

func stampSteamGalDetail(r models.SteamGalDetailResult, at time.Time, fromCache bool) models.SteamGalDetailResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > steamGalTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) fetchSteamGalDetail(slug string) (models.SteamGalDetailResult, error) {
	body, err := c.fetchSteamGalHTML("/" + slug + ".html")
	if err != nil {
		return models.SteamGalDetailResult{}, err
	}
	item, ok := parseSteamGalDetail(string(body), slug)
	if !ok {
		return models.SteamGalDetailResult{}, errSteamGalEmpty
	}
	return item, nil
}

func parseSteamGalDetail(body, slug string) (models.SteamGalDetailResult, bool) {
	name := steamGalDetailName(body)
	if name == "" {
		return models.SteamGalDetailResult{}, false
	}
	steamURL, appID := steamGalStore(body)
	if appID == 0 {
		appID = steamGalAppID(slug, body)
	}
	if steamURL == "" && appID > 0 {
		steamURL = "https://store.steampowered.com/app/" + strconv.Itoa(appID)
	}
	return models.SteamGalDetailResult{
		Slug: slug, Name: name, URL: steamGalBaseURL + "/" + slug + ".html",
		Image: steamGalDetailImage(body), AppID: appID, SteamURL: steamURL,
		Price: steamGalCell(body, "当前价格"), Lowest: steamGalCell(body, "历史最低"),
		Alias: steamGalCell(body, "游戏别名"), Review: steamGalCell(body, "好评率"),
		Maker: steamGalDetailMaker(body), Intro: steamGalIntro(body),
		CachedAt: time.Now().UTC().Format(time.RFC3339),
	}, true
}

func steamGalDetailName(body string) string {
	t := htmlUnescapeText(hikariFirst(steamGalTitleRe, body))
	if t != "" && !strings.EqualFold(t, "Steam上的中文Galgame") {
		return t
	}
	t = htmlUnescapeText(hikariFirst(steamGalNameRe, body))
	if t != "" {
		return t
	}
	return htmlUnescapeText(steamGalCell(body, "游戏别名"))
}

func steamGalStore(body string) (string, int) {
	m := steamGalStoreRe.FindStringSubmatch(body)
	if len(m) < 2 {
		return "", 0
	}
	n, _ := strconv.Atoi(m[1])
	return "https://store.steampowered.com/app/" + m[1], n
}

func steamGalCell(body, label string) string {
	needle := "<td>" + label + "</td>"
	i := strings.Index(body, needle)
	if i < 0 {
		return ""
	}
	rest := body[i+len(needle):]
	td, end := strings.Index(rest, "<td>"), strings.Index(rest, "</td>")
	if td < 0 || end < 0 || td > end {
		return ""
	}
	return htmlUnescapeText(rest[td+4 : end])
}

func steamGalIntro(body string) string {
	if i := strings.Index(body, `id="comments"`); i >= 0 {
		body = body[:i]
	}
	needle := `class="mdui-card-content mdui-typo"`
	i := strings.LastIndex(body, needle)
	if i < 0 {
		return ""
	}
	rest := body[i+len(needle):]
	if j := strings.Index(rest, ">"); j >= 0 {
		rest = rest[j+1:]
	}
	if k := strings.Index(rest, "</div>"); k >= 0 {
		rest = rest[:k]
	}
	if strings.Contains(rest, "商店链接") || strings.Contains(rest, "<table") {
		return ""
	}
	return htmlUnescapeText(rest)
}

func steamGalDetailImage(body string) string {
	all := steamGalImgRe.FindAllStringSubmatch(body, -1)
	for _, m := range all {
		if strings.Contains(m[1], "header") {
			return m[1]
		}
	}
	if len(all) > 0 {
		return all[0][1]
	}
	return ""
}

func steamGalDetailMaker(body string) string {
	if i := strings.Index(body, `id="comments"`); i >= 0 {
		body = body[:i]
	}
	tags := steamGalTagRe.FindAllStringSubmatch(body, -1)
	if len(tags) == 0 {
		return ""
	}
	return htmlUnescapeText(tags[len(tags)-1][1])
}

func loadSteamGalDetailCache(slug string) (models.SteamGalDetailResult, time.Time, bool) {
	steamGalDetailMu.Lock()
	defer steamGalDetailMu.Unlock()
	raw, err := os.ReadFile(steamGalDetailPath())
	if err != nil {
		return models.SteamGalDetailResult{}, time.Time{}, false
	}
	var d steamGalDetailCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return models.SteamGalDetailResult{}, time.Time{}, false
	}
	rec, ok := d.Items[slug]
	if !ok || rec.Result.Name == "" {
		return models.SteamGalDetailResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.SteamGalDetailResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveSteamGalDetailCache(slug string, result models.SteamGalDetailResult) {
	steamGalDetailMu.Lock()
	defer steamGalDetailMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := steamGalDetailCacheFile{Version: 1, Items: map[string]steamGalDetailCacheRec{}}
	if raw, err := os.ReadFile(steamGalDetailPath()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Items == nil {
		d.Items = map[string]steamGalDetailCacheRec{}
	}
	d.Items[slug] = steamGalDetailCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(steamGalDetailPath(), raw, 0o600)
}
