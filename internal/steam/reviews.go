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

func (c *Client) PeekReviewCache(appIDs []int, cc string) []models.AppReviewItem {
	cc = storeCC(cc)
	uniq := uniqueAppIDList(appIDs)
	if len(uniq) == 0 {
		return nil
	}
	c.hydrateReviewCache(uniq, cc)
	c.hydrateReviewFailClass(uniq, cc)
	out := make([]models.AppReviewItem, 0, len(uniq))
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range uniq {
		item, ok := c.reviews[detailKey(id, cc)]
		if !ok || item.Pending {
			continue
		}
		if item.ReviewFailed && item.FailKind == "" {
			continue
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) FetchAppReviews(appIDs []int, cc string) ([]models.AppReviewItem, string) {
	return c.FetchAppReviewsWithProgress(appIDs, cc, nil)
}

func (c *Client) RefreshReviewItem(appID int, cc string) ([]models.AppReviewItem, string) {
	cc = storeCC(cc)
	if appID <= 0 {
		return nil, ""
	}
	c.InvalidateReviewCache(appID, cc)
	dropFailClass("review", appID, cc)
	failed, lastErr := c.fetchReviewBatchWithRetry(context.Background(), []int{appID}, cc)
	warn := ""
	if isNetworkAbort(lastErr) {
		warn = netAbortHint
	} else if isRateLimited(lastErr) {
		c.stretchReview.Store(true)
	}
	if len(failed) > 0 {
		c.markReviewFailed(failed, cc, failReasonOf(lastErr))
		warn = joinWarn(warn, "评测获取失败，请稍后重试")
	}
	_ = c.classifyReviewFails(context.Background(), []int{appID}, cc, 1, 1, 0, 0, nil)
	return c.reviewsInOrder([]int{appID}, cc), warn
}

func (c *Client) FetchAppReviewsWithProgress(appIDs []int, cc string, progress func(done, total, failed, success int, batch []models.AppReviewItem)) ([]models.AppReviewItem, string) {
	c.reviewJobMu.Lock()
	defer c.reviewJobMu.Unlock()
	if warn := storeBlockWarn(); warn != "" {
		return nil, warn
	}
	ctx := c.replaceReviewCtx()
	c.stretchReview.Store(false)
	pace := &enrichPace{}

	cc = storeCC(cc)
	if len(appIDs) == 0 {
		return nil, ""
	}
	uniq := uniqueAppIDList(appIDs)
	c.hydrateReviewCache(uniq, cc)
	c.hydrateReviewFailClass(uniq, cc)
	need := c.uncachedReviewIDs(uniq, cc)
	c.dropReviewResults(need, cc)
	total := len(uniq)
	done := total - len(need)
	failN := 0
	okN := c.countReviewOK(uniq, cc)
	emitReviewProgress(progress, done, total, failN, okN, nil)
	warn := ""
	if len(need) == 0 {
		return c.reviewsInOrder(appIDs, cc), ""
	}
	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var rateHits atomic.Int32
	var rateStopped atomic.Bool
	runIDWorkers(ctx, need, storeWorkers, enrichGate("review"), func() time.Duration {
		if c.stretchReview.Load() || pace.slowMode() {
			return storeSlowGap
		}
		return storeWorkerGap
	}, func(ctx context.Context, id int) error {
		item, lastErr := c.fetchSingleReviewWithRetry(ctx, id, cc)
		if isCanceled(lastErr) || ctx.Err() != nil {
			return lastErr
		}
		applyJobPace(pace, &c.stretchReview, lastErr)
		noteJobRateLimit(&rateHits, &rateStopped, stop, lastErr)
		if lastErr != nil {
			c.markReviewFailed([]int{id}, cc, failReasonOf(lastErr))
			return lastErr
		}
		if item.CachedAt == "" {
			item.CachedAt = time.Now().UTC().Format(time.RFC3339)
		}
		c.putReview(item, cc)
		if item.ReviewFailed {
			return nil
		}
		persistReviewItems([]models.AppReviewItem{item}, cc)
		return nil
	}, func(id int, err error) {
		if isCanceled(err) {
			return
		}
		done++
		failN = c.countReviewFailed(uniq, cc)
		okN = c.countReviewOK(uniq, cc)
		emitReviewProgress(progress, done, total, failN, okN, c.reviewsFor([]int{id}, cc))
	})
	c.failUnfinishedReviews(uniq, cc, ctx.Err())
	failN = c.countReviewFailed(uniq, cc)
	okN = c.countReviewOK(uniq, cc)
	if ctx.Err() == nil {
		_ = c.classifyReviewFails(ctx, uniq, cc, done, total, failN, okN, progress)
		failN = c.countReviewFailed(uniq, cc)
		okN = c.countReviewOK(uniq, cc)
	}
	if rateStopped.Load() {
		warn = storeRateLimitMsg
	} else {
		warn = joinWarn(warn, c.summarizeReviews(uniq, cc))
	}
	return c.reviewsInOrder(appIDs, cc), warn
}

func (c *Client) failUnfinishedReviews(appIDs []int, cc string, jobErr error) {
	if isCanceled(jobErr) {
		return
	}
	left := make([]int, 0)
	c.reviewMu.Lock()
	for _, id := range appIDs {
		item, ok := c.reviews[detailKey(id, cc)]
		if !ok || item.Pending {
			left = append(left, id)
		}
	}
	c.reviewMu.Unlock()
	if len(left) == 0 {
		return
	}
	c.markReviewFailed(left, cc, "获取失败")
}

func emitReviewProgress(progress func(done, total, failed, success int, batch []models.AppReviewItem), done, total, failed, success int, batch []models.AppReviewItem) {
	if progress == nil {
		return
	}
	progress(done, total, failed, success, batch)
}

func (c *Client) dropReviewResults(appIDs []int, cc string) {
	if len(appIDs) == 0 {
		return
	}
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		item, ok := c.reviews[key]
		if ok && !item.ReviewFailed && !item.Pending {
			continue
		}
		delete(c.reviews, key)
	}
}

func (c *Client) countReviewOK(appIDs []int, cc string) int {
	n := 0
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.reviews[detailKey(id, cc)]
		if ok && !item.ReviewFailed && !item.Pending {
			n++
		}
	}
	return n
}

func (c *Client) countReviewFailed(appIDs []int, cc string) int {
	n := 0
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.reviews[detailKey(id, cc)]; ok && item.ReviewFailed {
			n++
		}
	}
	return n
}

func (c *Client) reviewsFor(appIDs []int, cc string) []models.AppReviewItem {
	out := make([]models.AppReviewItem, 0, len(appIDs))
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		if item, ok := c.reviews[detailKey(id, cc)]; ok {
			out = append(out, item)
		}
	}
	return out
}

func (c *Client) uncachedReviewIDs(appIDs []int, cc string) []int {
	out := make([]int, 0, len(appIDs))
	seen := map[int]bool{}
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		item, ok := c.reviews[detailKey(id, cc)]
		if ok && !item.Pending && (!item.ReviewFailed || item.FailKind != "") {
			continue
		}
		out = append(out, id)
	}
	return out
}

func (c *Client) reviewsInOrder(appIDs []int, cc string) []models.AppReviewItem {
	out := make([]models.AppReviewItem, 0, len(appIDs))
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		item, ok := c.reviews[detailKey(id, cc)]
		if !ok {
			item = models.AppReviewItem{AppID: id, Pending: true}
		}
		out = append(out, item)
	}
	return out
}

func (c *Client) markReviewFailed(appIDs []int, cc, reason string) {
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		item, ok := c.reviews[key]
		if ok && !item.ReviewFailed && !item.Pending {
			continue
		}
		c.reviews[key] = models.AppReviewItem{
			AppID:        id,
			ReviewFailed: true,
			FailReason:   reason,
		}
	}
}

func (c *Client) putReview(item models.AppReviewItem, cc string) {
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	c.reviews[detailKey(item.AppID, cc)] = item
}

func (c *Client) InvalidateReviewCache(appID int, cc string) {
	cc = storeCC(cc)
	key := detailKey(appID, cc)
	c.reviewMu.Lock()
	delete(c.reviews, key)
	c.reviewMu.Unlock()
	dropReviewFileKey(appID, cc)
}

func (c *Client) fetchReviewBatchWithRetry(ctx context.Context, appIDs []int, cc string) ([]int, error) {
	failed := make([]int, 0)
	var lastErr error
	saved := make([]models.AppReviewItem, 0, len(appIDs))
	for _, id := range appIDs {
		if ctx.Err() != nil {
			return append(failed, remainingAfter(appIDs, id)...), ctx.Err()
		}
		item, err := c.fetchSingleReviewWithRetry(ctx, id, cc)
		if err != nil {
			lastErr = err
			if isCanceled(err) || ctx.Err() != nil {
				return append(failed, remainingAfter(appIDs, id)...), err
			}
			if isRateLimited(err) {
				c.stretchReview.Store(true)
			}
			failed = append(failed, id)
			continue
		}
		if item.CachedAt == "" {
			item.CachedAt = time.Now().UTC().Format(time.RFC3339)
		}
		c.putReview(item, cc)
		if !item.ReviewFailed {
			saved = append(saved, item)
		} else {
			failed = append(failed, id)
		}
	}
	persistReviewItems(saved, cc)
	return failed, lastErr
}

func remainingAfter(ids []int, current int) []int {
	out := []int{}
	seen := false
	for _, id := range ids {
		if id == current {
			seen = true
			out = append(out, id)
			continue
		}
		if seen {
			out = append(out, id)
		}
	}
	return out
}

func (c *Client) fetchSingleReviewWithRetry(ctx context.Context, appID int, cc string) (models.AppReviewItem, error) {
	var lastErr error
	var lastItem models.AppReviewItem
	for attempt := 0; attempt <= priceMaxRetries; attempt++ {
		if ctx.Err() != nil {
			return models.AppReviewItem{}, ctx.Err()
		}
		if attempt > 0 {
			wait := priceRetryWait
			if isRateLimited(lastErr) {
				wait = store429Wait
			}
			if err := sleepCtx(ctx, wait); err != nil {
				return models.AppReviewItem{}, err
			}
		}
		item, err := c.fetchSingleReview(appID, cc)
		if err == nil && !item.ReviewFailed {
			return item, nil
		}
		if err != nil {
			lastErr = err
			if isCanceled(err) {
				return models.AppReviewItem{}, err
			}
			if isRateLimited(err) {
				c.stretchReview.Store(true)
				if attempt >= 1 {
					return models.AppReviewItem{}, err
				}
			}
			continue
		}
		lastItem = item
		lastErr = nil
	}
	if lastErr != nil {
		return models.AppReviewItem{}, lastErr
	}
	if lastItem.AppID == 0 {
		lastItem.AppID = appID
		lastItem.ReviewFailed = true
		lastItem.FailReason = "重试2次后仍失败"
	}
	return lastItem, nil
}

func (c *Client) fetchSingleReview(appID int, cc string) (models.AppReviewItem, error) {
	rawURL := fmt.Sprintf("https://store.steampowered.com/appreviews/%d", appID)
	params := url.Values{}
	params.Set("json", "1")
	params.Set("language", reviewLanguage(cc))
	params.Set("purchase_type", "all")
	params.Set("num_per_page", "0")
	params.Set("filter", "summary")
	params.Set("cc", cc)

	body, status, err := c.getJSON(rawURL, params)
	if err != nil && status == 0 {
		return models.AppReviewItem{}, err
	}
	if errors.Is(err, ErrRateLimited) || status == 429 {
		return models.AppReviewItem{}, ErrRateLimited
	}
	if err := checkHTTPStatus(status); err != nil {
		if errors.Is(err, ErrRateLimited) {
			return models.AppReviewItem{}, err
		}
		return models.AppReviewItem{AppID: appID, ReviewFailed: true, FailReason: failReasonOf(err)}, nil
	}

	var parsed struct {
		Success      int `json:"success"`
		QuerySummary struct {
			TotalReviews    int    `json:"total_reviews"`
			TotalPositive   int    `json:"total_positive"`
			TotalNegative   int    `json:"total_negative"`
			ReviewScore     int    `json:"review_score"`
			ReviewScoreDesc string `json:"review_score_desc"`
		} `json:"query_summary"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.AppReviewItem{}, fmt.Errorf("评测接口解析失败: %v", err)
	}

	item := models.AppReviewItem{AppID: appID}
	if parsed.Success != 1 {
		item.ReviewScore = "无评测数据"
		return item, nil
	}
	q := parsed.QuerySummary
	item.TotalReviews = q.TotalReviews
	item.TotalPositive = q.TotalPositive
	item.TotalNegative = q.TotalNegative
	item.ReviewScore = q.ReviewScoreDesc
	if item.ReviewScore == "" {
		item.ReviewScore = fmt.Sprintf("%d/10", q.ReviewScore)
	}
	if q.TotalReviews > 0 {
		item.PositivePercent = fmt.Sprintf("%.0f%%", float64(q.TotalPositive)*100/float64(q.TotalReviews))
	}
	return item, nil
}

func reviewLanguage(cc string) string {
	switch strings.ToUpper(strings.TrimSpace(cc)) {
	case "CN":
		return "schinese"
	case "TW", "HK", "MO":
		return "tchinese"
	case "JP":
		return "japanese"
	case "KR":
		return "koreana"
	case "RU":
		return "russian"
	case "DE":
		return "german"
	case "FR":
		return "french"
	case "ES", "MX", "AR", "CL", "CO", "PE":
		return "spanish"
	case "BR":
		return "brazilian"
	case "TH":
		return "thai"
	default:
		return "english"
	}
}
