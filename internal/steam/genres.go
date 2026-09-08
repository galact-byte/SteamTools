package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"SteamTools/internal/models"
)

const genreRateAbortHint = "标签补全中断，已完成部分已保存"

type genreProgressFn func(done, total, failed, success int, batch []models.AppGenreItem)

func (c *Client) FetchAppGenres(appIDs []int, cc string) ([]models.AppGenreItem, error) {
	items, _ := c.FetchAppGenresWithProgress(appIDs, cc, nil)
	return items, nil
}

func (c *Client) PeekGenreCache(appIDs []int, cc string) []models.AppGenreItem {
	uniq := uniqueAppIDList(appIDs)
	if len(uniq) == 0 {
		return nil
	}
	c.hydrateGenreCache(uniq)
	c.hydrateGenreFailClass(uniq, cc)
	out := make([]models.AppGenreItem, 0, len(uniq))
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range uniq {
		item, ok := c.genres[id]
		if !ok {
			continue
		}
		if item.Failed && item.FailKind == "" {
			continue
		}
		if !item.Failed && len(item.Genres) == 0 {
			continue
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) FetchAppGenresWithProgress(appIDs []int, cc string, progress genreProgressFn) ([]models.AppGenreItem, string) {
	c.genreJobMu.Lock()
	defer c.genreJobMu.Unlock()
	if warn := storeBlockWarn(); warn != "" {
		return nil, warn
	}
	ctx := c.replaceGenreCtx()
	c.stretchGenre.Store(false)
	pace := &enrichPace{}

	cc = storeCC(cc)
	if len(appIDs) == 0 {
		return nil, ""
	}
	uniq := uniqueAppIDList(appIDs)
	c.hydrateGenreCache(uniq)
	c.hydrateGenreFailClass(uniq, cc)
	need := c.uncachedGenreIDs(uniq)
	c.dropGenreResults(need)
	total := len(uniq)
	done := total - len(need)
	failN := 0
	okN := c.countGenreOK(uniq)
	emitGenreProgress(progress, done, total, failN, okN, nil)
	warn := ""
	runIDWorkers(ctx, need, enrichWorkers, func() time.Duration {
		if c.stretchGenre.Load() || pace.slowMode() {
			return enrichSlowGap
		}
		return enrichWorkerGap
	}, func(ctx context.Context, id int) error {
		failed, lastErr := c.fetchGenreBatchWithRetry(ctx, []int{id}, cc)
		if isCanceled(lastErr) || ctx.Err() != nil {
			return lastErr
		}
		if isRateLimited(lastErr) {
			c.stretchGenre.Store(true)
			pace.noteRateLimited()
		}
		if len(failed) == 0 && isNetworkAbort(lastErr) {
			failed = []int{id}
		}
		if len(failed) > 0 {
			c.markGenreFailed(failed, failReasonOf(lastErr))
		}
		for _, it := range c.genreItemsFor([]int{id}) {
			pace.noteItem(it.Failed || len(it.Genres) == 0)
		}
		return lastErr
	}, func(id int, err error) {
		if isCanceled(err) {
			return
		}
		done++
		failN = c.countGenreFailed(uniq)
		okN = c.countGenreOK(uniq)
		emitGenreProgress(progress, done, total, failN, okN, c.genreItemsFor([]int{id}))
	})
	c.failUnfinishedGenres(uniq, ctx.Err())
	failN = c.countGenreFailed(uniq)
	okN = c.countGenreOK(uniq)
	if ctx.Err() == nil {
		_ = c.classifyGenreFails(ctx, uniq, cc, done, total, failN, okN, progress)
		failN = c.countGenreFailed(uniq)
		okN = c.countGenreOK(uniq)
	}
	warn = joinWarn(warn, c.summarizeGenres(uniq))
	return c.genresInOrder(appIDs), warn
}

func (c *Client) failUnfinishedGenres(appIDs []int, jobErr error) {
	if isCanceled(jobErr) {
		return
	}
	left := make([]int, 0)
	c.genreMu.Lock()
	for _, id := range appIDs {
		item, ok := c.genres[id]
		if !ok || (!item.Failed && len(item.Genres) == 0) {
			left = append(left, id)
		}
	}
	c.genreMu.Unlock()
	if len(left) == 0 {
		return
	}
	c.markGenreFailed(left, "获取失败")
}

func emitGenreProgress(progress genreProgressFn, done, total, failed, success int, batch []models.AppGenreItem) {
	if progress == nil {
		return
	}
	progress(done, total, failed, success, batch)
}

func (c *Client) uncachedGenreIDs(appIDs []int) []int {
	out := make([]int, 0, len(appIDs))
	seen := map[int]bool{}
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		item, ok := c.genres[id]
		if ok && ((!item.Failed && len(item.Genres) > 0) || item.FailKind != "") {
			continue
		}
		out = append(out, id)
	}
	return out
}

func (c *Client) genresInOrder(appIDs []int) []models.AppGenreItem {
	out := make([]models.AppGenreItem, 0, len(appIDs))
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.genres[id]
		if !ok {
			item = models.AppGenreItem{AppID: id}
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) genreItemsFor(appIDs []int) []models.AppGenreItem {
	out := make([]models.AppGenreItem, 0, len(appIDs))
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.genres[id]; ok {
			out = append(out, item)
		} else {
			out = append(out, models.AppGenreItem{AppID: id, Failed: true})
		}
	}
	return out
}

func (c *Client) markGenreFailed(appIDs []int, reason string) {
	if reason == "" {
		reason = "获取失败"
	}
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.genres[id]
		if ok && !item.Failed && len(item.Genres) > 0 {
			continue
		}
		c.genres[id] = models.AppGenreItem{AppID: id, Failed: true, FailReason: reason}
	}
}

func (c *Client) dropGenreResults(appIDs []int) {
	if len(appIDs) == 0 {
		return
	}
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		delete(c.genres, id)
	}
}

func (c *Client) countGenreOK(appIDs []int) int {
	n := 0
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.genres[id]
		if ok && !item.Failed && len(item.Genres) > 0 {
			n++
		}
	}
	return n
}

func (c *Client) countGenreFailed(appIDs []int) int {
	n := 0
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.genres[id]; ok && item.Failed {
			n++
		}
	}
	return n
}

func (c *Client) putGenre(item models.AppGenreItem) {
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	c.genres[item.AppID] = item
}

func (c *Client) failedGenreIDs(appIDs []int) []int {
	out := make([]int, 0)
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.genres[id]
		if !ok || item.Failed || len(item.Genres) == 0 {
			out = append(out, id)
		}
	}
	return out
}

func (c *Client) fetchGenreBatchWithRetry(ctx context.Context, appIDs []int, cc string) ([]int, error) {
	if len(appIDs) == 0 {
		return nil, nil
	}
	var lastErr error
	for attempt := 0; attempt <= priceMaxRetries; attempt++ {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if attempt > 0 {
			if err := sleepCtx(ctx, priceRetryWait); err != nil {
				return nil, err
			}
		}
		lastErr = c.fetchAppGenresBatch(appIDs, cc)
		if lastErr == nil {
			break
		}
		if isCanceled(lastErr) {
			return appIDs, lastErr
		}
		if isRateLimited(lastErr) {
			c.stretchGenre.Store(true)
		}
	}
	if lastErr != nil {
		return appIDs, lastErr
	}
	still := c.failedGenreIDs(appIDs)
	for attempt := 0; attempt < priceMaxRetries && len(still) > 0; attempt++ {
		if err := sleepCtx(ctx, priceRetryWait); err != nil {
			return still, err
		}
		if err := c.fetchAppGenresBatch(still, cc); err != nil {
			lastErr = err
			if isCanceled(err) {
				return still, err
			}
			if isRateLimited(err) {
				c.stretchGenre.Store(true)
			}
			continue
		}
		still = c.failedGenreIDs(still)
	}
	return still, lastErr
}

func (c *Client) fetchAppGenresBatch(appIDs []int, cc string) error {
	params := url.Values{}
	params.Set("appids", joinAppIDs(appIDs))
	params.Set("l", "schinese")
	body, status, err := c.getJSON(appDetailsURL, params)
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
	saved := make([]models.AppGenreItem, 0, len(appIDs))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, id := range appIDs {
		item := parseGenreEntry(id, parsed[fmt.Sprintf("%d", id)])
		if !item.Failed && len(item.Genres) > 0 {
			item.CachedAt = now
			saved = append(saved, item)
		}
		c.putGenre(item)
	}
	persistGenreItems(saved)
	return nil
}

func parseGenreEntry(id int, raw json.RawMessage) models.AppGenreItem {
	item := models.AppGenreItem{AppID: id, Failed: true, FailReason: "商店接口无返回"}
	if len(raw) == 0 {
		return item
	}
	var entry struct {
		Success bool `json:"success"`
		Data    struct {
			Name   string            `json:"name"`
			Genres []json.RawMessage `json:"genres"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &entry); err != nil || !entry.Success {
		item.FailReason = "商店接口解析失败"
		return item
	}
	item.Name = entry.Data.Name
	seen := map[string]bool{}
	for _, graw := range entry.Data.Genres {
		label := genreLabel(graw)
		if label == "" || seen[label] {
			continue
		}
		seen[label] = true
		item.Genres = append(item.Genres, label)
	}
	if len(item.Genres) == 0 {
		item.Failed = true
		item.FailReason = "无数据"
		return item
	}
	item.Failed = false
	item.FailReason = ""
	return item
}

func genreLabel(raw json.RawMessage) string {
	var obj struct {
		Description string `json:"description"`
		Name        string `json:"name"`
	}
	if json.Unmarshal(raw, &obj) == nil {
		if obj.Description != "" {
			return obj.Description
		}
		if obj.Name != "" {
			return obj.Name
		}
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	return ""
}
