package steam

import (
	"encoding/json"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

var (
	hikariDetailMu sync.Mutex
	hikariTitleRe  = regexp.MustCompile(`(?s)<title>\s*HIKARI FIELD STORE\s*\|\s*([^<]+)`)
	hikariHPRe     = regexp.MustCompile(`(?s)class="game-hp"[\s\S]{0,500}?href="(https://[^"]+)"`)
)

const hikariDetailCacheVersion = 2

type hikariDetailCacheFile struct {
	Version int                             `json:"version"`
	Items   map[string]hikariDetailCacheRec `json:"items"`
}

type hikariDetailCacheRec struct {
	At     string                        `json:"at"`
	Result models.HikariShopDetailResult `json:"result"`
}

func hikariDetailPath() string {
	return filepath.Join(settings.ConfigDir(), "hikari_shop_details.json")
}

func (c *Client) PeekHikariShopDetail(slug string) models.HikariShopDetailResult {
	cached, at, ok := loadHikariDetailCache(slug)
	if !ok {
		return models.HikariShopDetailResult{}
	}
	return stampHikariDetail(cached, at, true)
}

func (c *Client) GetHikariShopDetail(slug string) (models.HikariShopDetailResult, error) {
	if !hikariSlugRe.MatchString(slug) {
		return models.HikariShopDetailResult{}, ErrHikariUnavailable
	}
	cached, at, has := loadHikariDetailCache(slug)
	if has && time.Since(at) <= hikariListTTL {
		return stampHikariDetail(cached, at, true), nil
	}
	result, err := c.fetchHikariDetail(slug)
	if err != nil {
		return hikariDetailFallback(cached, at, has)
	}
	saveHikariDetailCache(slug, result)
	hikariBackfillName(slug, result.Name)
	return result, nil
}

func hikariDetailFallback(cached models.HikariShopDetailResult, at time.Time, has bool) (models.HikariShopDetailResult, error) {
	if has {
		out := stampHikariDetail(cached, at, true)
		out.Warning = "网络不可用，已显示过期缓存"
		return out, nil
	}
	return models.HikariShopDetailResult{}, ErrHikariUnavailable
}

func stampHikariDetail(r models.HikariShopDetailResult, at time.Time, fromCache bool) models.HikariShopDetailResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > hikariListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) fetchHikariDetail(slug string) (models.HikariShopDetailResult, error) {
	body, err := c.fetchHikariHTML("/shop/" + slug)
	if err != nil {
		return models.HikariShopDetailResult{}, err
	}
	item, ok := parseHikariDetail(string(body), slug)
	if !ok {
		return models.HikariShopDetailResult{}, errHikariEmpty
	}
	return item, nil
}

func parseHikariDetail(body, slug string) (models.HikariShopDetailResult, bool) {
	name := hikariCell(body, "游戏名称")
	if name == "" {
		name = strings.TrimSpace(hikariFirst(hikariTitleRe, body))
	}
	if name == "" {
		return models.HikariShopDetailResult{}, false
	}
	status, price := hikariListMeta(slug)
	return models.HikariShopDetailResult{
		Slug: slug, Name: name, URL: hikariBaseURL + "/shop/" + slug,
		Image: hikariImgBase + slug + ".jpg", Status: status, Price: price,
		Genre: hikariCell(body, "游戏类型"), Maker: hikariCell(body, "游戏品牌"),
		Publisher: hikariCell(body, "发行商"), Release: hikariCell(body, "发售日期"),
		Intro: hikariIntro(body), OfficialURL: strings.TrimSpace(hikariFirst(hikariHPRe, body)),
		CachedAt: time.Now().UTC().Format(time.RFC3339),
	}, true
}

func hikariCell(body, label string) string {
	needle := "<th>" + label + "</th>"
	i := strings.Index(body, needle)
	if i < 0 {
		return ""
	}
	rest := body[i+len(needle):]
	td, end := strings.Index(rest, "<td>"), strings.Index(rest, "</td>")
	if td < 0 || end < 0 || td > end {
		return ""
	}
	return stripHikariHTML(rest[td+4 : end])
}

func hikariIntro(body string) string {
	i := strings.Index(body, "<h3>游戏介绍</h3>")
	if i < 0 {
		return ""
	}
	rest := body[i:]
	w := strings.Index(rest, `class="wrap"`)
	if w < 0 {
		return ""
	}
	rest = rest[w:]
	gt := strings.Index(rest, ">")
	if gt < 0 {
		return ""
	}
	rest = rest[gt+1:]
	end := len(rest)
	if pic := strings.Index(rest, `class="intro-pic"`); pic >= 0 {
		end = pic
	}
	if sec := strings.Index(rest, "</section>"); sec >= 0 && sec < end {
		end = sec
	}
	chunk := rest[:end]
	if lt := strings.LastIndex(chunk, "<"); lt >= 0 && !strings.Contains(chunk[lt:], ">") {
		chunk = chunk[:lt]
	}
	return stripHikariHTML(chunk)
}

func stripHikariHTML(s string) string {
	s = html.UnescapeString(humbleTagRe.ReplaceAllString(s, " "))
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.Join(strings.Fields(s), " ")
}

func hikariListMeta(slug string) (string, string) {
	cached, _, ok := loadHikariListCache()
	if !ok {
		return "", ""
	}
	for _, it := range cached.Items {
		if it.Slug == slug {
			return it.Status, it.Price
		}
	}
	return "", ""
}

func hikariBackfillName(slug, name string) {
	cached, at, ok := loadHikariListCache()
	if !ok || name == "" {
		return
	}
	n := 0
	for i, it := range cached.Items {
		if it.Slug == slug && it.Name == "" {
			cached.Items[i].Name = name
			n++
		}
	}
	if n == 0 {
		return
	}
	cached.CachedAt = at.UTC().Format(time.RFC3339)
	saveHikariListCache(cached)
}

func loadHikariDetailCache(slug string) (models.HikariShopDetailResult, time.Time, bool) {
	hikariDetailMu.Lock()
	defer hikariDetailMu.Unlock()
	raw, err := os.ReadFile(hikariDetailPath())
	if err != nil {
		return models.HikariShopDetailResult{}, time.Time{}, false
	}
	var d hikariDetailCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil || d.Version < hikariDetailCacheVersion {
		return models.HikariShopDetailResult{}, time.Time{}, false
	}
	rec, ok := d.Items[slug]
	if !ok || rec.Result.Name == "" {
		return models.HikariShopDetailResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.HikariShopDetailResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func hikariDetailNames() map[string]string {
	hikariDetailMu.Lock()
	defer hikariDetailMu.Unlock()
	out := map[string]string{}
	raw, err := os.ReadFile(hikariDetailPath())
	if err != nil {
		return out
	}
	var d hikariDetailCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return out
	}
	for slug, rec := range d.Items {
		if rec.Result.Name != "" {
			out[slug] = rec.Result.Name
		}
	}
	return out
}

func saveHikariDetailCache(slug string, result models.HikariShopDetailResult) {
	hikariDetailMu.Lock()
	defer hikariDetailMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := hikariDetailCacheFile{Version: hikariDetailCacheVersion, Items: map[string]hikariDetailCacheRec{}}
	if raw, err := os.ReadFile(hikariDetailPath()); err == nil {
		var old hikariDetailCacheFile
		if json.Unmarshal(raw, &old) == nil && old.Version >= hikariDetailCacheVersion && old.Items != nil {
			d.Items = old.Items
		}
	}
	if d.Items == nil {
		d.Items = map[string]hikariDetailCacheRec{}
	}
	d.Items[slug] = hikariDetailCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(hikariDetailPath(), raw, 0o600)
}
