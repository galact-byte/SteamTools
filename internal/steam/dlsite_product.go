package steam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

type dlsiteProductCacheFile struct {
	Version int                              `json:"version"`
	Items   map[string]dlsiteProductCacheRec `json:"items"`
}

type dlsiteProductCacheRec struct {
	At     string                     `json:"at"`
	Result models.DlsiteProductResult `json:"result"`
}

var dlsiteProductMu sync.Mutex

func dlsiteProductFile() string {
	return filepath.Join(settings.ConfigDir(), "dlsite_products.json")
}

func stampDlsiteProduct(r models.DlsiteProductResult, at time.Time, fromCache bool) models.DlsiteProductResult {
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > dlsiteListTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	return r
}

func (c *Client) PeekDlsiteProduct(workno string) models.DlsiteProductResult {
	cached, at, ok := loadDlsiteProductCache(dlsiteNormWorkNo(workno))
	if !ok {
		return models.DlsiteProductResult{}
	}
	return stampDlsiteProduct(cached, at, true)
}

func (c *Client) GetDlsiteProduct(workno string) (models.DlsiteProductResult, error) {
	workno = dlsiteNormWorkNo(workno)
	if workno == "" {
		return models.DlsiteProductResult{}, ErrDlsiteUnavailable
	}
	cached, at, has := loadDlsiteProductCache(workno)
	if has && time.Since(at) <= dlsiteListTTL && cached.Name != "" {
		return stampDlsiteProduct(cached, at, true), nil
	}
	result, err := c.fetchDlsiteProduct(workno)
	if err != nil {
		if has {
			out := stampDlsiteProduct(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.DlsiteProductResult{}, ErrDlsiteUnavailable
	}
	saveDlsiteProductCache(workno, result)
	return result, nil
}

func (c *Client) fetchDlsiteProduct(workno string) (models.DlsiteProductResult, error) {
	sites := dlsiteSitesFor(workno)
	var last error
	for _, site := range sites {
		item, err := c.fetchDlsiteProductAt(site, workno)
		if err != nil {
			last = err
			continue
		}
		if item.Name != "" {
			return item, nil
		}
	}
	if last != nil {
		return models.DlsiteProductResult{}, last
	}
	return models.DlsiteProductResult{}, errDlsiteEmpty
}

func (c *Client) fetchDlsiteProductAt(site, workno string) (models.DlsiteProductResult, error) {
	out := models.DlsiteProductResult{
		WorkNo: workno,
		URL:    dlsiteWorkURL(site, workno),
		Image:  dlsiteCoverURL(workno),
		Site:   site,
	}
	rawURL := dlsiteOrigin + "/" + site + "/api/=/product.json?workno=" + workno
	body, err := c.fetchDlsiteJSON(rawURL, site)
	if err == nil {
		if parsed, ok := parseDlsiteProductJSON(body, site, workno); ok {
			out = parsed
		}
	}
	ajax := c.fetchDlsiteAjax(site, []string{workno})
	if raw, ok := ajax[workno]; ok {
		list := mergeDlsiteAjax(models.DlsiteItem{
			WorkNo: workno, URL: out.URL, Image: out.Image, Site: out.Site,
			Name: out.Name, Maker: out.Maker, MakerID: out.MakerID,
		}, raw)
		out.Name = firstNonEmpty(out.Name, list.Name)
		out.Maker = firstNonEmpty(out.Maker, list.Maker)
		out.MakerID = firstNonEmpty(out.MakerID, list.MakerID)
		out.Price = firstNonEmpty(list.Price, out.Price)
		out.Original = firstNonEmpty(list.Original, out.Original)
		out.Discount = firstNonEmpty(list.Discount, out.Discount)
		out.Rating = firstNonEmpty(list.Rating, out.Rating)
		out.DLCount = firstNonEmpty(list.DLCount, out.DLCount)
		out.Release = firstNonEmpty(out.Release, list.Release)
		out.WorkType = firstNonEmpty(out.WorkType, list.WorkType)
		out.Age = firstNonEmpty(out.Age, list.Age)
		out.OnSale = list.OnSale || out.OnSale
		out.Image = firstNonEmpty(list.Image, out.Image)
		out.Site = firstNonEmpty(list.Site, out.Site)
		out.URL = dlsiteWorkURL(out.Site, workno)
		var am map[string]json.RawMessage
		if json.Unmarshal(raw, &am) == nil {
			out.RateCount = dlsiteJSONText(am["rate_count"])
		}
	}
	if out.Name == "" {
		return models.DlsiteProductResult{}, errDlsiteEmpty
	}
	out.CachedAt = time.Now().UTC().Format(time.RFC3339)
	return out, nil
}

func parseDlsiteProductJSON(body []byte, site, workno string) (models.DlsiteProductResult, bool) {
	var arr []json.RawMessage
	if json.Unmarshal(body, &arr) == nil && len(arr) > 0 {
		return parseDlsiteProductObj(arr[0], site, workno)
	}
	var keyed map[string]json.RawMessage
	if json.Unmarshal(body, &keyed) == nil {
		if v, ok := keyed[workno]; ok {
			return parseDlsiteProductObj(v, site, workno)
		}
		for k, v := range keyed {
			if dlsiteNormWorkNo(k) == workno {
				return parseDlsiteProductObj(v, site, workno)
			}
		}
	}
	return parseDlsiteProductObj(body, site, workno)
}

func parseDlsiteProductObj(raw json.RawMessage, site, workno string) (models.DlsiteProductResult, bool) {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil || len(m) == 0 {
		return models.DlsiteProductResult{}, false
	}
	get := func(keys ...string) json.RawMessage {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				return v
			}
		}
		return nil
	}
	name := dlsiteJSONText(get("work_name"))
	if name == "" {
		return models.DlsiteProductResult{}, false
	}
	sid := firstNonEmpty(dlsiteJSONText(get("site_id")), site)
	out := models.DlsiteProductResult{
		WorkNo:     firstNonEmpty(dlsiteNormWorkNo(dlsiteJSONText(get("workno"))), workno),
		Name:       name,
		Site:       dlsiteSite(sid),
		Maker:      dlsiteJSONText(get("maker_name")),
		MakerID:    strings.ToUpper(dlsiteJSONText(get("maker_id"))),
		Release:    strings.TrimSpace(strings.Replace(dlsiteJSONText(get("regist_date")), " 00:00:00", "", 1)),
		WorkType:   firstNonEmpty(dlsiteJSONText(get("work_type_string")), dlsiteJSONText(get("work_type"))),
		Intro:      dlsitePlain(firstNonEmpty(dlsiteJSONText(get("intro_s")), dlsiteJSONText(get("intro")))),
		Age:        dlsiteAgeLabel(dlsiteJSONInt(get("age_category"))),
		Genres:     dlsiteNameList(get("genres", "genre")),
		VoiceBy:    dlsiteCreatorNames(get("creators"), "voice_by"),
		IllustBy:   dlsiteCreatorNames(get("creators"), "illust_by"),
		ScenarioBy: dlsiteCreatorNames(get("creators"), "scenario_by"),
	}
	out.URL = dlsiteWorkURL(out.Site, out.WorkNo)
	if img := dlsiteNestedURL(get("image_main", "work_image")); img != "" {
		out.Image = img
	} else {
		out.Image = dlsiteCoverURL(out.WorkNo)
	}
	out.Samples = dlsiteSampleURLs(get("image_samples", "sample_images"))
	return out, true
}

func dlsiteNestedURL(raw json.RawMessage) string {
	if u := dlsiteAbsURL(dlsiteJSONText(raw)); strings.HasPrefix(u, "http") {
		return u
	}
	var obj map[string]json.RawMessage
	if json.Unmarshal(raw, &obj) != nil {
		return ""
	}
	return dlsiteAbsURL(dlsiteJSONText(obj["url"]))
}

func dlsiteNameList(raw json.RawMessage) []string {
	var arr []map[string]json.RawMessage
	if json.Unmarshal(raw, &arr) == nil {
		out := make([]string, 0, len(arr))
		seen := map[string]bool{}
		for _, it := range arr {
			name := dlsiteJSONText(it["name"])
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
		return out
	}
	var ss []string
	if json.Unmarshal(raw, &ss) == nil {
		return ss
	}
	return nil
}

func dlsiteCreatorNames(creators json.RawMessage, key string) []string {
	var obj map[string]json.RawMessage
	if json.Unmarshal(creators, &obj) != nil {
		return nil
	}
	return dlsiteNameList(obj[key])
}

func dlsiteSampleURLs(raw json.RawMessage) []string {
	var arr []map[string]json.RawMessage
	if json.Unmarshal(raw, &arr) == nil {
		out := make([]string, 0, len(arr))
		for _, it := range arr {
			u := dlsiteAbsURL(dlsiteJSONText(it["url"]))
			if u != "" {
				out = append(out, u)
			}
		}
		return out
	}
	var ss []string
	if json.Unmarshal(raw, &ss) == nil {
		out := make([]string, 0, len(ss))
		for _, s := range ss {
			if u := dlsiteAbsURL(s); u != "" {
				out = append(out, u)
			}
		}
		return out
	}
	return nil
}

func loadDlsiteProductCache(workno string) (models.DlsiteProductResult, time.Time, bool) {
	dlsiteProductMu.Lock()
	defer dlsiteProductMu.Unlock()
	raw, err := os.ReadFile(dlsiteProductFile())
	if err != nil {
		return models.DlsiteProductResult{}, time.Time{}, false
	}
	var d dlsiteProductCacheFile
	if json.Unmarshal(raw, &d) != nil || len(d.Items) == 0 {
		return models.DlsiteProductResult{}, time.Time{}, false
	}
	rec, ok := d.Items[workno]
	if !ok || rec.Result.Name == "" {
		return models.DlsiteProductResult{}, time.Time{}, false
	}
	at, ok := browseAge(rec.At)
	if !ok {
		return models.DlsiteProductResult{}, time.Time{}, false
	}
	return rec.Result, at, true
}

func saveDlsiteProductCache(workno string, result models.DlsiteProductResult) {
	dlsiteProductMu.Lock()
	defer dlsiteProductMu.Unlock()
	if os.MkdirAll(settings.ConfigDir(), 0o755) != nil {
		return
	}
	d := dlsiteProductCacheFile{Version: 1, Items: map[string]dlsiteProductCacheRec{}}
	if raw, err := os.ReadFile(dlsiteProductFile()); err == nil {
		_ = json.Unmarshal(raw, &d)
	}
	if d.Items == nil {
		d.Items = map[string]dlsiteProductCacheRec{}
	}
	d.Items[workno] = dlsiteProductCacheRec{At: result.CachedAt, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(dlsiteProductFile(), raw, 0o600)
}
