package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	FailKindRegion = "region"
	FailKindNoData = "nodata"

	FailReasonRegion = "区域限制（本区未上架）"
	FailReasonNoData = "真无数据（已下架/DLC/非游戏）"

	failClassTTL = 12 * time.Hour
	probeCC      = "US"
	probeGap     = 2 * time.Second
)

type failClassFile struct {
	Version int                     `json:"version"`
	Home    map[string]failClassRec `json:"home"`
	Probe   map[string]failProbeRec `json:"probe"`
}

type failClassRec struct {
	AppID  int    `json:"appId"`
	Type   string `json:"type"`
	HomeCC string `json:"homeCc"`
	Kind   string `json:"kind"`
	Name   string `json:"name,omitempty"`
	At     string `json:"at"`
}

type failProbeRec struct {
	AppID int    `json:"appId"`
	Type  string `json:"type"`
	CC    string `json:"cc"`
	OK    bool   `json:"ok"`
	Name  string `json:"name,omitempty"`
	At    string `json:"at"`
}

var failClassMu sync.Mutex

func failClassPath() string {
	return filepath.Join(settings.ConfigDir(), "enrich_fail_class.json")
}

func emptyFailClassFile() failClassFile {
	return failClassFile{Version: 1, Home: map[string]failClassRec{}, Probe: map[string]failProbeRec{}}
}

func failHomeKey(typ string, appID int, cc string) string {
	return fmt.Sprintf("%s:%d:%s", typ, appID, strings.ToUpper(storeCC(cc)))
}

func failProbeKey(typ string, appID int) string {
	return fmt.Sprintf("%s:%d:%s", typ, appID, probeCC)
}

func loadFailClassLocked() failClassFile {
	raw, err := os.ReadFile(failClassPath())
	if err != nil {
		return emptyFailClassFile()
	}
	var d failClassFile
	if json.Unmarshal(raw, &d) != nil {
		return emptyFailClassFile()
	}
	if d.Home == nil {
		d.Home = map[string]failClassRec{}
	}
	if d.Probe == nil {
		d.Probe = map[string]failProbeRec{}
	}
	d.Version = 1
	now := time.Now()
	for k, rec := range d.Home {
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > failClassTTL {
			delete(d.Home, k)
		}
	}
	for k, rec := range d.Probe {
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > failClassTTL {
			delete(d.Probe, k)
		}
	}
	return d
}

func saveFailClassLocked(d failClassFile) {
	d.Version = 1
	if d.Home == nil {
		d.Home = map[string]failClassRec{}
	}
	if d.Probe == nil {
		d.Probe = map[string]failProbeRec{}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(failClassPath(), raw, 0o600)
}

func lookupHomeClass(typ string, appID int, cc string) (failClassRec, bool) {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	rec, ok := d.Home[failHomeKey(typ, appID, cc)]
	if !ok {
		return failClassRec{}, false
	}
	at, err := time.Parse(time.RFC3339, rec.At)
	if err != nil || time.Since(at) > failClassTTL {
		return failClassRec{}, false
	}
	return rec, true
}

func lookupProbeClass(typ string, appID int) (failProbeRec, bool) {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	rec, ok := d.Probe[failProbeKey(typ, appID)]
	if !ok {
		return failProbeRec{}, false
	}
	at, err := time.Parse(time.RFC3339, rec.At)
	if err != nil || time.Since(at) > failClassTTL {
		return failProbeRec{}, false
	}
	return rec, true
}

func persistHomeClass(typ string, appID int, cc, kind, name string) {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	d.Home[failHomeKey(typ, appID, cc)] = failClassRec{
		AppID:  appID,
		Type:   typ,
		HomeCC: storeCC(cc),
		Kind:   kind,
		Name:   name,
		At:     time.Now().UTC().Format(time.RFC3339),
	}
	saveFailClassLocked(d)
}

func persistProbeClass(typ string, appID int, ok bool, name string) {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	d.Probe[failProbeKey(typ, appID)] = failProbeRec{
		AppID: appID,
		Type:  typ,
		CC:    probeCC,
		OK:    ok,
		Name:  name,
		At:    time.Now().UTC().Format(time.RFC3339),
	}
	saveFailClassLocked(d)
}

func dropFailClass(typ string, appID int, cc string) {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	delete(d.Home, failHomeKey(typ, appID, cc))
	delete(d.Probe, failProbeKey(typ, appID))
	saveFailClassLocked(d)
}

func isUSRegion(cc string) bool {
	return storeCC(cc) == probeCC
}

func isTransientFail(reason string) bool {
	r := strings.TrimSpace(reason)
	if r == "" {
		return false
	}
	if r == "获取失败" {
		return true
	}
	if strings.Contains(r, "网络") || strings.Contains(r, "限流") || strings.Contains(r, "超时") {
		return true
	}
	if strings.Contains(r, "HTTP") {
		return true
	}
	return false
}

func classReason(kind string) string {
	if kind == FailKindRegion {
		return FailReasonRegion
	}
	return FailReasonNoData
}

func (c *Client) hydrateStoreFailClass(appIDs []int, cc string) {
	cc = storeCC(cc)
	failClassMu.Lock()
	file := loadFailClassLocked()
	failClassMu.Unlock()
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		if item, ok := c.details[key]; ok && item.FailKind != "" && !item.Pending {
			continue
		}
		rec, ok := file.Home[failHomeKey("store", id, cc)]
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || time.Since(at) > failClassTTL {
			continue
		}
		item, exists := c.details[key]
		if !exists {
			item = models.AppDetailItem{AppID: id}
		}
		item.PriceFailed = true
		item.Pending = false
		item.FailKind = rec.Kind
		item.FailReason = classReason(rec.Kind)
		item.CachedAt = rec.At
		if rec.Name != "" && !isRealAppName(item.Name) {
			item.Name = rec.Name
		}
		c.details[key] = item
	}
}

func (c *Client) hydrateGenreFailClass(appIDs []int, cc string) {
	cc = storeCC(cc)
	failClassMu.Lock()
	file := loadFailClassLocked()
	failClassMu.Unlock()
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.genres[id]; ok && item.FailKind != "" {
			continue
		}
		rec, ok := file.Home[failHomeKey("genre", id, cc)]
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || time.Since(at) > failClassTTL {
			continue
		}
		item, exists := c.genres[id]
		if !exists {
			item = models.AppGenreItem{AppID: id}
		}
		if !item.Failed && len(item.Genres) > 0 {
			continue
		}
		item.Failed = true
		item.FailKind = rec.Kind
		item.FailReason = classReason(rec.Kind)
		item.CachedAt = rec.At
		if rec.Name != "" && item.Name == "" {
			item.Name = rec.Name
		}
		c.genres[id] = item
	}
}

func (c *Client) hydrateReviewFailClass(appIDs []int, cc string) {
	cc = storeCC(cc)
	failClassMu.Lock()
	file := loadFailClassLocked()
	failClassMu.Unlock()
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		if item, ok := c.reviews[key]; ok && item.FailKind != "" && !item.Pending {
			continue
		}
		rec, ok := file.Home[failHomeKey("review", id, cc)]
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || time.Since(at) > failClassTTL {
			continue
		}
		item, exists := c.reviews[key]
		if !exists {
			item = models.AppReviewItem{AppID: id}
		}
		if !item.ReviewFailed && item.FailKind == "" && item.ReviewScore != "无评测数据" && item.TotalReviews > 0 {
			continue
		}
		item.ReviewFailed = true
		item.Pending = false
		item.FailKind = rec.Kind
		item.FailReason = classReason(rec.Kind)
		item.CachedAt = rec.At
		c.reviews[key] = item
	}
}

func (c *Client) applyStoreClass(id int, cc, kind, name string) {
	cc = storeCC(cc)
	reason := classReason(kind)
	now := time.Now().UTC().Format(time.RFC3339)
	c.detailMu.Lock()
	item, ok := c.details[detailKey(id, cc)]
	if !ok {
		item = models.AppDetailItem{AppID: id, Name: fmt.Sprintf("AppID %d", id)}
	}
	item.PriceFailed = true
	item.Pending = false
	item.FailKind = kind
	item.FailReason = reason
	item.CachedAt = now
	if name != "" && isRealAppName(name) {
		item.Name = name
	}
	c.details[detailKey(id, cc)] = item
	c.detailMu.Unlock()
	persistHomeClass("store", id, cc, kind, item.Name)
}

func (c *Client) applyGenreClass(id int, cc, kind, name string) {
	cc = storeCC(cc)
	reason := classReason(kind)
	now := time.Now().UTC().Format(time.RFC3339)
	c.genreMu.Lock()
	item, ok := c.genres[id]
	if !ok {
		item = models.AppGenreItem{AppID: id}
	}
	item.Failed = true
	item.Genres = nil
	item.FailKind = kind
	item.FailReason = reason
	item.CachedAt = now
	if name != "" {
		item.Name = name
	}
	c.genres[id] = item
	c.genreMu.Unlock()
	persistHomeClass("genre", id, cc, kind, item.Name)
}

func (c *Client) classifyGenresFromStore(appIDs []int, cc string) {
	cc = storeCC(cc)
	for _, id := range appIDs {
		c.classifyOneGenreFromStore(id, cc)
	}
}

func (c *Client) classifyOneGenreFromStore(id int, cc string) {
	c.genreMu.Lock()
	g, ok := c.genres[id]
	c.genreMu.Unlock()
	if ok && ((!g.Failed && len(g.Genres) > 0) || g.FailKind != "") {
		return
	}
	c.detailMu.Lock()
	st, sok := c.details[detailKey(id, cc)]
	c.detailMu.Unlock()
	if !sok {
		return
	}
	kind := st.FailKind
	if kind == "" && !st.PriceFailed && !st.Unsupported {
		kind = FailKindNoData
	}
	if kind == "" {
		return
	}
	c.applyGenreClass(id, cc, kind, st.Name)
}

func (c *Client) applyReviewClass(id int, cc, kind string) {
	cc = storeCC(cc)
	reason := classReason(kind)
	now := time.Now().UTC().Format(time.RFC3339)
	c.reviewMu.Lock()
	item, ok := c.reviews[detailKey(id, cc)]
	if !ok {
		item = models.AppReviewItem{AppID: id}
	}
	item.ReviewFailed = true
	item.Pending = false
	item.FailKind = kind
	item.FailReason = reason
	item.CachedAt = now
	c.reviews[detailKey(id, cc)] = item
	c.reviewMu.Unlock()
	persistHomeClass("review", id, cc, kind, "")
}

func (c *Client) storeNeedsClass(id int, cc string) bool {
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	item, ok := c.details[detailKey(id, cc)]
	if !ok || item.Pending || item.FailKind != "" {
		return false
	}
	if isTransientFail(item.FailReason) {
		return false
	}
	if item.Unsupported {
		return true
	}
	return item.PriceFailed
}

func (c *Client) genreNeedsClass(id int) bool {
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	item, ok := c.genres[id]
	if !ok || item.FailKind != "" {
		return false
	}
	if !item.Failed && len(item.Genres) > 0 {
		return false
	}
	if isTransientFail(item.FailReason) {
		return false
	}
	return item.Failed || len(item.Genres) == 0
}

func (c *Client) reviewNeedsClass(id int, cc string) bool {
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	item, ok := c.reviews[detailKey(id, cc)]
	if !ok || item.Pending || item.FailKind != "" {
		return false
	}
	if isTransientFail(item.FailReason) {
		return false
	}
	if item.ReviewFailed {
		return true
	}
	return item.ReviewScore == "无评测数据"
}

func (c *Client) probeStoreUS(ctx context.Context, id int) (ok bool, name string, err error) {
	if ctx.Err() != nil {
		return false, "", ctx.Err()
	}
	c.hydratePriceCache([]int{id}, probeCC)
	c.detailMu.Lock()
	if item, exists := c.details[detailKey(id, probeCC)]; exists && !item.Pending && !item.PriceFailed {
		c.detailMu.Unlock()
		n := item.Name
		if !isRealAppName(n) {
			n = ""
		}
		return true, n, nil
	}
	c.detailMu.Unlock()

	params := url.Values{}
	params.Set("appids", strconv.Itoa(id))
	params.Set("cc", "us")
	params.Set("l", "schinese")
	body, status, err := c.getJSON(appDetailsURL, params)
	if err != nil && status == 0 {
		return false, "", err
	}
	if status == 429 {
		return false, "", ErrRateLimited
	}
	if status != 200 {
		return false, "", httpStatusErr(status)
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(body, &parsed); err != nil {
		return false, "", fmt.Errorf("商店接口解析失败: %v", err)
	}
	item := parseDetailEntry(id, parsed[fmt.Sprintf("%d", id)])
	genre := parseGenreEntry(id, parsed[fmt.Sprintf("%d", id)])
	ok = !item.PriceFailed
	name = ""
	if isRealAppName(item.Name) {
		name = item.Name
	}
	if ok {
		if item.CachedAt == "" {
			item.CachedAt = time.Now().UTC().Format(time.RFC3339)
		}
		c.putDetail(item, probeCC)
		persistPriceItems([]models.AppDetailItem{item}, probeCC)
	}
	c.putGenre(genre)
	if !genre.Failed && len(genre.Genres) > 0 {
		persistGenreItems([]models.AppGenreItem{genre})
	}
	persistProbeClass("store", id, ok, name)
	return ok, name, nil
}

func (c *Client) probeGenreUS(ctx context.Context, id int) (ok bool, name string, err error) {
	if ctx.Err() != nil {
		return false, "", ctx.Err()
	}
	params := url.Values{}
	params.Set("appids", strconv.Itoa(id))
	params.Set("cc", "us")
	params.Set("l", "schinese")
	body, status, err := c.getJSON(appDetailsURL, params)
	if err != nil && status == 0 {
		return false, "", err
	}
	if status == 429 {
		return false, "", ErrRateLimited
	}
	if status != 200 {
		return false, "", httpStatusErr(status)
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(body, &parsed); err != nil {
		return false, "", fmt.Errorf("商店接口解析失败: %v", err)
	}
	item := parseGenreEntry(id, parsed[fmt.Sprintf("%d", id)])
	ok = !item.Failed && len(item.Genres) > 0
	name = item.Name
	persistProbeClass("genre", id, ok, name)
	return ok, name, nil
}

func (c *Client) probeReviewUS(ctx context.Context, id int) (ok bool, err error) {
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	c.hydrateReviewCache([]int{id}, probeCC)
	c.reviewMu.Lock()
	if item, exists := c.reviews[detailKey(id, probeCC)]; exists && !item.Pending && !item.ReviewFailed && item.ReviewScore != "无评测数据" {
		c.reviewMu.Unlock()
		return true, nil
	}
	c.reviewMu.Unlock()

	item, err := c.fetchSingleReview(id, probeCC)
	if err != nil {
		return false, err
	}
	ok = !item.ReviewFailed && item.ReviewScore != "无评测数据"
	if ok {
		if item.CachedAt == "" {
			item.CachedAt = time.Now().UTC().Format(time.RFC3339)
		}
		c.putReview(item, probeCC)
		persistReviewItems([]models.AppReviewItem{item}, probeCC)
	}
	persistProbeClass("review", id, ok, "")
	return ok, nil
}

func (c *Client) cachedFailKind(typ string, appID int, cc string) (kind, name string, ok bool) {
	if rec, hit := lookupHomeClass(typ, appID, cc); hit {
		return rec.Kind, rec.Name, true
	}
	if isUSRegion(cc) {
		return FailKindNoData, "", true
	}
	if rec, hit := lookupProbeClass(typ, appID); hit {
		if rec.OK {
			return FailKindRegion, rec.Name, true
		}
		return FailKindNoData, rec.Name, true
	}
	return "", "", false
}

func kindFromProbe(ok bool) string {
	if ok {
		return FailKindRegion
	}
	return FailKindNoData
}

func (c *Client) classifyStoreFails(ctx context.Context, appIDs []int, cc string, done, total, failN, okN int, progress func(done, total, failed, success int, batch []models.AppDetailItem)) error {
	cc = storeCC(cc)
	need := make([]int, 0)
	for _, id := range appIDs {
		if c.storeNeedsClass(id, cc) {
			need = append(need, id)
		}
	}
	for _, id := range need {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		kind, name, hit := c.cachedFailKind("store", id, cc)
		if !hit {
			if err := sleepCtx(ctx, probeGap); err != nil {
				return err
			}
			ok, n, err := c.probeStoreUS(ctx, id)
			if err != nil {
				if isCanceled(err) {
					return err
				}
				if isRateLimited(err) {
					c.stretchStore.Store(true)
					return err
				}
				continue
			}
			kind, name = kindFromProbe(ok), n
		}
		c.applyStoreClass(id, cc, kind, name)
		if progress != nil {
			progress(done, total, failN, okN, c.detailsFor([]int{id}, cc))
		}
	}
	return nil
}

func (c *Client) classifyGenreFails(ctx context.Context, appIDs []int, cc string, done, total, failN, okN int, progress genreProgressFn) error {
	cc = storeCC(cc)
	need := make([]int, 0)
	for _, id := range appIDs {
		if c.genreNeedsClass(id) {
			need = append(need, id)
		}
	}
	for _, id := range need {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		kind, name, hit := c.cachedFailKind("genre", id, cc)
		if !hit {
			if err := sleepCtx(ctx, probeGap); err != nil {
				return err
			}
			ok, n, err := c.probeGenreUS(ctx, id)
			if err != nil {
				if isCanceled(err) {
					return err
				}
				if isRateLimited(err) {
					c.stretchGenre.Store(true)
					return err
				}
				continue
			}
			kind, name = kindFromProbe(ok), n
		}
		c.applyGenreClass(id, cc, kind, name)
		if progress != nil {
			progress(done, total, failN, okN, c.genreItemsFor([]int{id}))
		}
	}
	return nil
}

func (c *Client) classifyReviewFails(ctx context.Context, appIDs []int, cc string, done, total, failN, okN int, progress func(done, total, failed, success int, batch []models.AppReviewItem)) error {
	cc = storeCC(cc)
	need := make([]int, 0)
	for _, id := range appIDs {
		if c.reviewNeedsClass(id, cc) {
			need = append(need, id)
		}
	}
	for _, id := range need {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		kind, _, hit := c.cachedFailKind("review", id, cc)
		if !hit {
			if err := sleepCtx(ctx, probeGap); err != nil {
				return err
			}
			ok, err := c.probeReviewUS(ctx, id)
			if err != nil {
				if isCanceled(err) {
					return err
				}
				if isRateLimited(err) {
					c.stretchReview.Store(true)
					return err
				}
				continue
			}
			kind = kindFromProbe(ok)
		}
		c.applyReviewClass(id, cc, kind)
		if progress != nil {
			progress(done, total, failN, okN, c.reviewsFor([]int{id}, cc))
		}
	}
	return nil
}
