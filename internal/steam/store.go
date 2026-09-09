package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"SteamTools/internal/models"
)

const (
	appDetailsURL   = "https://store.steampowered.com/api/appdetails"
	priceFailHint   = "该区服价格获取失败，请切换区服或稍后重试"
	priceBatchGap   = enrichBatchGap
	priceRetryWait  = enrichRetryWait
	priceMaxRetries = enrichMaxRetries
	netAbortHint    = "网络异常，已完成部分已保存"
)

func wishlistCacheCC(cc string) string {
	return "WL-" + storeCC(cc)
}

func (c *Client) PeekStoreCache(appIDs []int, cc string) []models.AppDetailItem {
	return c.peekStoreCacheKeyed(appIDs, storeCC(cc), true)
}

func (c *Client) PeekWishlistStoreCache(appIDs []int, cc string) []models.AppDetailItem {
	cc = storeCC(cc)
	c.promoteWLCache(uniqueAppIDList(appIDs), cc)
	return c.peekStoreCacheKeyed(appIDs, cc, true)
}

func (c *Client) promoteWLCache(ids []int, cc string) {
	if len(ids) == 0 {
		return
	}
	wl := wishlistCacheCC(cc)
	c.hydratePriceCache(ids, cc)
	c.hydratePriceCache(ids, wl)
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range ids {
		if item, ok := c.details[detailKey(id, cc)]; ok && !item.Pending {
			continue
		}
		item, ok := c.details[detailKey(id, wl)]
		if !ok || item.Pending {
			continue
		}
		c.details[detailKey(id, cc)] = item
	}
}

func (c *Client) peekStoreCacheKeyed(appIDs []int, cc string, withFailClass bool) []models.AppDetailItem {
	uniq := uniqueAppIDList(appIDs)
	if len(uniq) == 0 {
		return nil
	}
	c.hydratePriceCache(uniq, cc)
	if withFailClass {
		c.hydrateStoreFailClass(uniq, cc)
	}
	out := make([]models.AppDetailItem, 0, len(uniq))
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range uniq {
		item, ok := c.details[detailKey(id, cc)]
		if !ok || item.Pending {
			continue
		}
		if item.PriceFailed && item.FailKind == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) FetchAppDetails(appIDs []int, cc string) ([]models.AppDetailItem, string) {
	return c.FetchAppDetailsWithProgress(appIDs, cc, nil)
}

func (c *Client) RefreshStoreItem(appID int, cc string) ([]models.AppDetailItem, string) {
	cc = storeCC(cc)
	if appID <= 0 {
		return nil, ""
	}
	c.InvalidateStoreCache(appID, cc)
	dropFailClass("store", appID, cc)
	failed, lastErr := c.fetchBatchWithRetry(context.Background(), []int{appID}, cc, cc, true)
	warn := ""
	if isNetworkAbort(lastErr) {
		warn = netAbortHint
	} else if isRateLimited(lastErr) {
		c.stretchStore.Store(true)
	}
	if len(failed) > 0 {
		c.markPriceFailed(failed, cc, failReasonOf(lastErr))
		warn = joinWarn(warn, priceFailHint)
	}
	_ = c.classifyStoreFails(context.Background(), []int{appID}, cc, 1, 1, 0, 0, nil)
	c.classifyGenresFromStore([]int{appID}, cc)
	return c.detailsInOrder([]int{appID}, cc), warn
}

func (c *Client) FetchAppDetailsWithProgress(appIDs []int, cc string, progress func(done, total, failed, success int, batch []models.AppDetailItem)) ([]models.AppDetailItem, string) {
	return c.FetchAppDetailsWithCtx(nil, appIDs, cc, progress)
}

func storeWaitWarn(err error) string {
	if isCanceled(err) {
		return ""
	}
	return "商店补价通道正忙或已取消"
}

func (c *Client) FetchAppDetailsWithCtx(parent context.Context, appIDs []int, cc string, progress func(done, total, failed, success int, batch []models.AppDetailItem)) ([]models.AppDetailItem, string) {
	if parent == nil {
		parent = context.Background()
	}
	if err := c.acquireStoreJob(parent); err != nil {
		return nil, storeWaitWarn(err)
	}
	defer c.releaseStoreJob()
	ctx := c.bindStoreCancel(parent)
	cc = storeCC(cc)
	return c.runAppDetailsJob(ctx, appIDs, cc, cc, true, true, progress)
}

func (c *Client) FetchWishlistAppDetails(appIDs []int, cc string, progress func(done, total, failed, success int, batch []models.AppDetailItem)) ([]models.AppDetailItem, string) {
	region := storeCC(cc)
	uniq := uniqueAppIDList(appIDs)
	if len(uniq) == 0 {
		return nil, ""
	}
	c.promoteWLCache(uniq, region)
	c.hydrateStoreFailClass(uniq, region)
	needClass := false
	for _, id := range uniq {
		if c.storeNeedsClass(id, region) {
			needClass = true
			break
		}
	}
	if len(c.uncachedIDs(uniq, region)) == 0 && !needClass {
		okN := c.countPriceOK(uniq, region)
		emitStoreProgress(progress, len(uniq), len(uniq), 0, okN, nil)
		return c.detailsInOrder(appIDs, region), ""
	}
	ctx := c.replaceWishlistCtx()
	if err := c.acquireStoreJob(ctx); err != nil {
		return nil, storeWaitWarn(err)
	}
	defer c.releaseStoreJob()
	_, warn := c.runAppDetailsJob(ctx, appIDs, region, region, true, false, progress)
	if ctx.Err() == nil {
		okN := c.countPriceOK(uniq, region)
		failN := c.countPriceFailed(uniq, region)
		_ = c.classifyStoreFails(ctx, uniq, region, len(uniq), len(uniq), failN, okN, progress)
		if alert := keepNetworkWarn(warn); alert != "" {
			warn = joinWarn(alert, c.summarizeStore(uniq, region))
		} else {
			warn = c.summarizeStore(uniq, region)
		}
	}
	return c.detailsInOrder(appIDs, region), warn
}

func keepNetworkWarn(warn string) string {
	for _, p := range strings.Split(warn, "；") {
		if strings.Contains(p, "无法连接") || strings.Contains(p, "网络") || strings.Contains(p, "限流") || strings.Contains(p, "已取消") {
			return p
		}
	}
	return ""
}

func (c *Client) runAppDetailsJob(ctx context.Context, appIDs []int, apiCC, cacheCC string, sendCC, classify bool, progress func(done, total, failed, success int, batch []models.AppDetailItem)) ([]models.AppDetailItem, string) {
	c.stretchStore.Store(false)
	pace := &enrichPace{}
	if len(appIDs) == 0 {
		return nil, ""
	}
	uniq := uniqueAppIDList(appIDs)
	c.hydratePriceCache(uniq, cacheCC)
	if classify {
		c.hydrateStoreFailClass(uniq, cacheCC)
		c.hydrateGenreCache(uniq)
		c.hydrateGenreFailClass(uniq, apiCC)
	}
	need := c.uncachedIDs(uniq, cacheCC)
	if classify {
		need = mergeAppIDs(need, c.uncachedGenreIDs(uniq))
	}
	c.dropPriceResults(need, cacheCC)
	total := len(uniq)
	done := total - len(need)
	failN := 0
	okN := c.countPriceOK(uniq, cacheCC)
	emitStoreProgress(progress, done, total, failN, okN, nil)
	warn := ""
	if len(need) == 0 {
		if classify {
			c.classifyGenresFromStore(uniq, cacheCC)
		}
		return c.detailsInOrder(appIDs, cacheCC), ""
	}
	if ctx.Err() != nil {
		return c.detailsInOrder(appIDs, cacheCC), ""
	}
	if block := storeBlockWarn(); block != "" {
		return c.detailsInOrder(appIDs, cacheCC), block
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var rateHits atomic.Int32
	var rateStopped atomic.Bool
	runIDWorkers(ctx, need, storeWorkers, enrichGate("store"), func() time.Duration {
		if c.stretchStore.Load() || pace.slowMode() {
			return storeSlowGap
		}
		return storeWorkerGap
	}, func(ctx context.Context, id int) error {
		failed, lastErr := c.fetchBatchWithRetry(ctx, []int{id}, apiCC, cacheCC, sendCC)
		if isCanceled(lastErr) || ctx.Err() != nil {
			return lastErr
		}
		applyJobPace(pace, &c.stretchStore, lastErr)
		noteJobRateLimit(&rateHits, &rateStopped, stop, lastErr)
		if len(failed) == 0 && isNetworkAbort(lastErr) {
			failed = []int{id}
		}
		if len(failed) > 0 {
			c.markPriceFailed(failed, cacheCC, failReasonOf(lastErr))
		}
		return lastErr
	}, func(id int, err error) {
		if isCanceled(err) {
			return
		}
		done++
		failN = c.countPriceFailed(uniq, cacheCC)
		okN = c.countPriceOK(uniq, cacheCC)
		emitStoreProgress(progress, done, total, failN, okN, c.detailsFor([]int{id}, cacheCC))
	})
	c.failUnfinishedStore(uniq, cacheCC, ctx.Err())
	failN = c.countPriceFailed(uniq, cacheCC)
	okN = c.countPriceOK(uniq, cacheCC)
	if classify && ctx.Err() == nil {
		_ = c.classifyStoreFails(ctx, uniq, cacheCC, done, total, failN, okN, progress)
		c.failUnfinishedGenres(uniq, ctx.Err())
		c.classifyGenresFromStore(uniq, cacheCC)
		failN = c.countPriceFailed(uniq, cacheCC)
		okN = c.countPriceOK(uniq, cacheCC)
	}
	if rateStopped.Load() {
		warn = storeRateLimitMsg
	} else {
		warn = joinWarn(warn, c.summarizeStore(uniq, cacheCC))
	}
	return c.detailsInOrder(appIDs, cacheCC), warn
}

func (c *Client) failUnfinishedStore(appIDs []int, cc string, jobErr error) {
	if isCanceled(jobErr) {
		return
	}
	left := make([]int, 0)
	c.detailMu.Lock()
	for _, id := range appIDs {
		item, ok := c.details[detailKey(id, cc)]
		if !ok || item.Pending {
			left = append(left, id)
		}
	}
	c.detailMu.Unlock()
	if len(left) == 0 {
		return
	}
	c.markPriceFailed(left, cc, "获取失败")
}

func emitStoreProgress(progress func(done, total, failed, success int, batch []models.AppDetailItem), done, total, failed, success int, batch []models.AppDetailItem) {
	if progress == nil {
		return
	}
	progress(done, total, failed, success, batch)
}

func emitPriceProgress(progress func(done, total int), done, total int) {
	if progress == nil {
		return
	}
	progress(done, total)
}

func uniqueAppIDList(appIDs []int) []int {
	return mergeAppIDs(appIDs)
}

func mergeAppIDs(lists ...[]int) []int {
	seen := map[int]bool{}
	out := make([]int, 0)
	for _, list := range lists {
		for _, id := range list {
			if id <= 0 || seen[id] {
				continue
			}
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (c *Client) uncachedIDs(appIDs []int, cc string) []int {
	out := make([]int, 0, len(appIDs))
	seen := map[int]bool{}
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		item, ok := c.details[detailKey(id, cc)]
		if ok && !item.Pending && (!item.PriceFailed || item.FailKind != "") {
			continue
		}
		out = append(out, id)
	}
	return out
}

func (c *Client) detailsInOrder(appIDs []int, cc string) []models.AppDetailItem {
	out := make([]models.AppDetailItem, 0, len(appIDs))
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.details[detailKey(id, cc)]
		if !ok {
			item = models.AppDetailItem{AppID: id, Name: fmt.Sprintf("AppID %d", id), Pending: true}
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) markPriceFailed(appIDs []int, cc, reason string) {
	if reason == "" {
		reason = "获取失败"
	}
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		item, ok := c.details[key]
		if ok && !item.PriceFailed && !item.Pending {
			continue
		}
		c.details[key] = models.AppDetailItem{
			AppID:       id,
			Name:        fmt.Sprintf("AppID %d", id),
			PriceFailed: true,
			FailReason:  reason,
		}
	}
}

func (c *Client) dropPriceResults(appIDs []int, cc string) {
	if len(appIDs) == 0 {
		return
	}
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		item, ok := c.details[key]
		if ok && !item.PriceFailed && !item.Pending {
			continue
		}
		delete(c.details, key)
	}
}

func (c *Client) countPriceOK(appIDs []int, cc string) int {
	n := 0
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.details[detailKey(id, cc)]
		if ok && !item.PriceFailed && !item.Pending {
			n++
		}
	}
	return n
}

func (c *Client) countPriceFailed(appIDs []int, cc string) int {
	n := 0
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.details[detailKey(id, cc)]; ok && item.PriceFailed {
			n++
		}
	}
	return n
}

func (c *Client) detailsFor(appIDs []int, cc string) []models.AppDetailItem {
	out := make([]models.AppDetailItem, 0, len(appIDs))
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.details[detailKey(id, cc)]; ok {
			out = append(out, item)
		}
	}
	return out
}

func (c *Client) failedIDs(appIDs []int, cc string) []int {
	out := make([]int, 0)
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.details[detailKey(id, cc)]
		if !ok || item.PriceFailed || item.Pending {
			out = append(out, id)
		}
	}
	return out
}

func (c *Client) putDetail(item models.AppDetailItem, cc string) {
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	c.details[detailKey(item.AppID, cc)] = item
}

func (c *Client) InvalidateStoreCache(appID int, cc string) {
	cc = storeCC(cc)
	key := detailKey(appID, cc)
	c.detailMu.Lock()
	delete(c.details, key)
	c.detailMu.Unlock()
	dropPriceFileKey(appID, cc)
}

func (c *Client) fetchBatchWithRetry(ctx context.Context, appIDs []int, apiCC, cacheCC string, sendCC bool) ([]int, error) {
	if len(appIDs) == 0 {
		return nil, nil
	}
	var lastErr error
	for attempt := 0; attempt <= priceMaxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if attempt > 0 {
			wait := priceRetryWait
			if isRateLimited(lastErr) {
				wait = store429Wait
			}
			if err := sleepCtx(ctx, wait); err != nil {
				return nil, err
			}
		}
		lastErr = c.fetchAppDetailsBatch(ctx, appIDs, apiCC, cacheCC, sendCC)
		if lastErr == nil {
			break
		}
		if isCanceled(lastErr) {
			return appIDs, lastErr
		}
		if isRateLimited(lastErr) {
			c.stretchStore.Store(true)
			if attempt >= 1 {
				return appIDs, lastErr
			}
			continue
		}
	}
	if lastErr != nil {
		return appIDs, lastErr
	}
	still := c.failedIDs(appIDs, cacheCC)
	for attempt := 0; attempt < priceMaxRetries && len(still) > 0; attempt++ {
		if err := sleepCtx(ctx, priceRetryWait); err != nil {
			return still, err
		}
		if err := c.fetchAppDetailsBatch(ctx, still, apiCC, cacheCC, sendCC); err != nil {
			lastErr = err
			if isCanceled(err) {
				return still, err
			}
			if isRateLimited(err) {
				c.stretchStore.Store(true)
				return still, err
			}
			continue
		}
		still = c.failedIDs(still, cacheCC)
	}
	return still, lastErr
}

func (c *Client) fetchAppDetailsBatch(ctx context.Context, appIDs []int, apiCC, cacheCC string, sendCC bool) error {
	params := url.Values{}
	params.Set("appids", joinAppIDs(appIDs))
	params.Set("l", "schinese")
	if sendCC {
		params.Set("cc", strings.ToLower(storeCC(apiCC)))
	}
	body, status, err := c.getJSONCtx(ctx, appDetailsURL, params)
	if err != nil && status == 0 {
		return err
	}
	if errors.Is(err, ErrRateLimited) || status == 429 {
		return ErrRateLimited
	}
	if status != 200 {
		return httpStatusErr(status)
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(body, &parsed); err != nil {
		return fmt.Errorf("商店接口解析失败: %v", err)
	}
	saved := make([]models.AppDetailItem, 0, len(appIDs))
	named := make([]models.AppDetailItem, 0, len(appIDs))
	genres := make([]models.AppGenreItem, 0, len(appIDs))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, id := range appIDs {
		item, genre := c.saveAppDetailsParsed(id, parsed[fmt.Sprintf("%d", id)], cacheCC, now)
		if isRealAppName(item.Name) {
			named = append(named, item)
		}
		if !item.PriceFailed {
			saved = append(saved, item)
		}
		if !genre.Failed && len(genre.Genres) > 0 {
			genres = append(genres, genre)
		}
	}
	persistPriceItems(saved, cacheCC)
	persistGenreItems(genres)
	persistAppNames(named)
	return nil
}

func (c *Client) saveAppDetailsParsed(id int, raw json.RawMessage, cacheCC, now string) (models.AppDetailItem, models.AppGenreItem) {
	item := parseDetailEntry(id, raw)
	if !item.PriceFailed && item.CachedAt == "" {
		item.CachedAt = now
	}
	genre := parseGenreEntry(id, raw)
	if !genre.Failed && len(genre.Genres) > 0 {
		genre.CachedAt = now
	}
	c.putDetail(item, cacheCC)
	c.putGenre(genre)
	return item, genre
}

func parseDetailEntry(id int, raw json.RawMessage) models.AppDetailItem {
	item := models.AppDetailItem{AppID: id, Name: fmt.Sprintf("AppID %d", id)}
	if len(raw) == 0 {
		item.PriceFailed = true
		item.FailReason = "商店接口无返回"
		return item
	}
	var entry storeDetailEntry
	if err := json.Unmarshal(raw, &entry); err != nil || !entry.Success {
		item.PriceFailed = true
		item.FailReason = "商店接口解析失败"
		return item
	}
	fillDetailData(&item, entry)
	return item
}

type storeDetailEntry struct {
	Success bool `json:"success"`
	Data    struct {
		Name          string `json:"name"`
		HeaderImage   string `json:"header_image"`
		IsFree        bool   `json:"is_free"`
		PriceOverview *struct {
			Currency         string `json:"currency"`
			FinalFormatted   string `json:"final_formatted"`
			InitialFormatted string `json:"initial_formatted"`
			Final            int    `json:"final"`
			Initial          int    `json:"initial"`
			DiscountPercent  int    `json:"discount_percent"`
		} `json:"price_overview"`
	} `json:"data"`
}

func fillDetailData(item *models.AppDetailItem, entry storeDetailEntry) {
	item.Name = entry.Data.Name
	item.HeaderImage = entry.Data.HeaderImage
	item.IsFree = entry.Data.IsFree
	if entry.Data.IsFree {
		item.Price = "免费"
		return
	}
	if entry.Data.PriceOverview == nil {
		item.Unsupported = true
		item.FailReason = "该区服暂不支持"
		item.Price = "该区服暂不支持"
		return
	}
	po := entry.Data.PriceOverview
	item.Price = po.FinalFormatted
	item.PriceCents = po.Final
	item.Currency = po.Currency
	item.InitialPrice = po.InitialFormatted
	item.InitialCents = po.Initial
	item.DiscountPercent = po.DiscountPercent
	item.IsDiscounted = po.DiscountPercent > 0
}

func (c *Client) fetchAppNames(appIDs []int, cc string) (map[int]string, error) {
	items, _ := c.FetchAppDetails(appIDs, cc)
	names := make(map[int]string, len(items))
	for _, item := range items {
		names[item.AppID] = item.Name
	}
	return names, nil
}

func detailKey(appID int, cc string) string {
	return fmt.Sprintf("%d:%s", appID, cc)
}

func indexDetails(items []models.AppDetailItem) map[int]models.AppDetailItem {
	out := make(map[int]models.AppDetailItem, len(items))
	for _, d := range items {
		out[d.AppID] = d
	}
	return out
}

func joinWarn(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" || a == b {
		return a
	}
	return a + "；" + b
}
