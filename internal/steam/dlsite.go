package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const dlsiteListTTL = 30 * time.Minute

var (
	ErrDlsiteUnavailable = errors.New("DLsite 获取失败，请检查代理或稍后重试")
	errDlsiteEmpty       = errors.New("empty")
	dlsiteListMu         sync.Mutex
)

type dlsiteListCacheFile struct {
	Version int                           `json:"version"`
	Pages   map[string]dlsiteListCacheRec `json:"pages"`
}

type dlsiteListCacheRec struct {
	At     string                  `json:"at"`
	Result models.DlsiteListResult `json:"result"`
}

func dlsiteListFile() string {
	return filepath.Join(settings.ConfigDir(), "dlsite_lists.json")
}

func dlsiteListKey(q models.DlsiteListQuery) string {
	q = normalizeDlsiteQuery(q)
	return strings.Join([]string{q.Kind, q.Site, q.Term, q.Order, fmt.Sprintf("%d", q.Page)}, "|")
}

func normalizeDlsiteQuery(q models.DlsiteListQuery) models.DlsiteListQuery {
	q.Kind = dlsiteKind(q.Kind)
	q.Site = dlsiteSite(q.Site)
	q.Page = dlsitePage(q.Page)
	q.Order = dlsiteOrder(q.Order)
	q.Term = strings.TrimSpace(q.Term)
	if q.Kind == "ranking" {
		q.Term = dlsiteRankTerm(q.Term)
		q.Order = ""
	}
	if q.Kind == "new" {
		q.Term = ""
		q.Order = ""
	}
	if q.Kind == "lookup" {
		q.Order = ""
		q.Page = 1
	}
	return q
}

func stampDlsiteList(r models.DlsiteListResult, at time.Time, fromCache bool) models.DlsiteListResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > dlsiteListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekDlsiteList(q models.DlsiteListQuery) models.DlsiteListResult {
	q = normalizeDlsiteQuery(q)
	cached, at, ok := loadDlsiteListCache(q)
	if !ok {
		return models.DlsiteListResult{}
	}
	return stampDlsiteList(cached, at, true)
}

func (c *Client) GetDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	q = normalizeDlsiteQuery(q)
	if q.Kind == "search" && q.Term == "" {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	if q.Kind == "circle" && q.Term == "" {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	if q.Kind == "lookup" && len(dlsiteParseWorkNos(q.Term)) == 0 {
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	result, err := c.fetchDlsiteList(q)
	if err != nil {
		cached, at, ok := loadDlsiteListCache(q)
		if ok {
			out := stampDlsiteList(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.DlsiteListResult{}, ErrDlsiteUnavailable
	}
	saveDlsiteListCache(q, result)
	return result, nil
}

func (c *Client) fetchDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	if q.Kind == "lookup" {
		ids := dlsiteParseWorkNos(q.Term)
		items := make([]models.DlsiteItem, 0, len(ids))
		for _, id := range ids {
			items = append(items, models.DlsiteItem{
				WorkNo: id, URL: dlsiteWorkURL(q.Site, id), Image: dlsiteCoverURL(id), Site: q.Site,
			})
		}
		items = c.enrichDlsiteAjax(q.Site, items)
		if !dlsiteHasNames(items) {
			return models.DlsiteListResult{}, errDlsiteEmpty
		}
		return models.DlsiteListResult{
			Kind: q.Kind, Site: q.Site, Term: q.Term, Page: 1, Pages: 1, Items: items, CachedAt: now,
		}, nil
	}

	body, err := c.fetchDlsiteHTML(dlsiteListURL(q), q.Site)
	if err != nil {
		return models.DlsiteListResult{}, err
	}
	items := parseDlsiteListHTML(string(body), q.Site)
	if len(items) == 0 && q.Kind == "search" {
		body, err = c.fetchDlsiteHTML(dlsiteSearchFallbackURL(q), q.Site)
		if err != nil {
			return models.DlsiteListResult{}, err
		}
		items = parseDlsiteListHTML(string(body), q.Site)
	}
	if len(items) == 0 {
		return models.DlsiteListResult{}, errDlsiteEmpty
	}
	pages := dlsiteGuessPages(q.Kind, q.Page, len(items), dlsiteMaxPage(string(body)))
	offset := (q.Page - 1) * len(items)
	if q.Kind == "ranking" {
		for i := range items {
			items[i].Rank = offset + i + 1
		}
	}
	items = c.enrichDlsiteAjax(q.Site, items)
	return models.DlsiteListResult{
		Kind: q.Kind, Site: q.Site, Term: q.Term, Order: q.Order,
		Page: q.Page, Pages: pages, Items: items, CachedAt: now,
	}, nil
}

func dlsiteHasNames(items []models.DlsiteItem) bool {
	for _, it := range items {
		if strings.TrimSpace(it.Name) != "" {
			return true
		}
	}
	return false
}

func (c *Client) enrichDlsiteAjax(site string, items []models.DlsiteItem) []models.DlsiteItem {
	ids := make([]string, 0, len(items))
	index := map[string]int{}
	for i, it := range items {
		id := dlsiteNormWorkNo(it.WorkNo)
		if id == "" {
			continue
		}
		ids = append(ids, id)
		index[id] = i
	}
	rawMap := c.fetchDlsiteAjax(site, ids)
	for id, raw := range rawMap {
		i, ok := index[id]
		if !ok {
			continue
		}
		items[i] = mergeDlsiteAjax(items[i], raw)
	}
	return items
}

func (c *Client) fetchDlsiteAjax(site string, ids []string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if len(ids) == 0 {
		return out
	}
	const batch = 50
	for i := 0; i < len(ids); i += batch {
		end := i + batch
		if end > len(ids) {
			end = len(ids)
		}
		part := c.fetchDlsiteAjaxBatch(site, ids[i:end])
		for k, v := range part {
			out[k] = v
		}
	}
	return out
}

func (c *Client) fetchDlsiteAjaxBatch(site string, ids []string) map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	if len(ids) == 0 {
		return out
	}
	sites := []string{dlsiteSite(site)}
	for _, alt := range dlsiteSitesFor(ids[0]) {
		if alt != sites[0] {
			sites = append(sites, alt)
		}
	}
	params := url.Values{}
	params.Set("product_id", strings.Join(ids, ","))
	for _, s := range sites {
		rawURL := fmt.Sprintf("%s/%s/product/info/ajax", dlsiteOrigin, s)
		h := dlsiteJSONHeaders(s)
		waitBrowseKind("dlsite")
		body, status, err := c.doGETExtra(context.Background(), rawURL, params, storeBrowserUA, "application/json", true, h)
		if err != nil || status < 200 || status >= 300 || len(body) == 0 {
			continue
		}
		var m map[string]json.RawMessage
		if json.Unmarshal(body, &m) != nil || len(m) == 0 {
			continue
		}
		for k, v := range m {
			out[dlsiteNormWorkNo(k)] = v
		}
		if len(out) > 0 {
			return out
		}
	}
	return out
}

func dlsiteHTMLHeaders(site string) http.Header {
	h := http.Header{}
	h.Set("Cookie", "adultchecked=1; locale=zh_CN")
	h.Set("Referer", dlsiteOrigin+"/"+dlsiteSite(site)+"/")
	return h
}

func dlsiteJSONHeaders(site string) http.Header {
	h := dlsiteHTMLHeaders(site)
	h.Set("X-Requested-With", "XMLHttpRequest")
	return h
}

func (c *Client) fetchDlsiteHTML(rawURL, site string) ([]byte, error) {
	waitBrowseKind("dlsite")
	body, status, err := c.doGETExtra(context.Background(), rawURL, nil, storeBrowserUA, "text/html", true, dlsiteHTMLHeaders(site))
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrDlsiteUnavailable
	}
	return body, nil
}

func (c *Client) fetchDlsiteJSON(rawURL, site string) ([]byte, error) {
	waitBrowseKind("dlsite")
	body, status, err := c.doGETExtra(context.Background(), rawURL, nil, storeBrowserUA, "application/json", true, dlsiteJSONHeaders(site))
	if err != nil && status == 0 {
		return nil, err
	}
	if status == 429 {
		return nil, ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return nil, ErrDlsiteUnavailable
	}
	return body, nil
}

func loadDlsiteListCache(q models.DlsiteListQuery) (models.DlsiteListResult, time.Time, bool) {
	dlsiteListMu.Lock()
	defer dlsiteListMu.Unlock()
	raw, err := os.ReadFile(dlsiteListFile())
	if err != nil {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	var d dlsiteListCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Pages) == 0 {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	rec, ok := d.Pages[dlsiteListKey(q)]
	if !ok || len(rec.Result.Items) == 0 {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.DlsiteListResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveDlsiteListCache(q models.DlsiteListQuery, result models.DlsiteListResult) {
	dlsiteListMu.Lock()
	defer dlsiteListMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := dlsiteListCacheFile{Version: 1, Pages: map[string]dlsiteListCacheRec{}}
	if raw, err := os.ReadFile(dlsiteListFile()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Pages == nil {
		d.Pages = map[string]dlsiteListCacheRec{}
	}
	d.Pages[dlsiteListKey(q)] = dlsiteListCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(dlsiteListFile(), raw, 0o600)
}
