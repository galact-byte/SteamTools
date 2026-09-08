package steam

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/httpx"
)

const (
	enrichBatchSize  = 3
	enrichBatchGap   = 1500 * time.Millisecond
	enrichRetryWait  = 2 * time.Second
	enrichMaxRetries = 2
	enrichSlowGap    = 3 * time.Second
	enrichSlowAfter  = 3
	enrichWorkers    = 3
	enrichWorkerGap  = 400 * time.Millisecond
)

type enrichPace struct {
	mu          sync.Mutex
	consecutive int
	slow        bool
}

func (p *enrichPace) gap() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.slow {
		return enrichSlowGap
	}
	return enrichBatchGap
}

func (p *enrichPace) noteItem(failed bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !failed {
		p.consecutive = 0
		return
	}
	p.consecutive++
	if p.consecutive >= enrichSlowAfter {
		p.slow = true
	}
}

func (p *enrichPace) noteRateLimited() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.slow = true
}

func (p *enrichPace) slowMode() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.slow
}

type startGate struct {
	mu   sync.Mutex
	last time.Time
}

func (g *startGate) wait(ctx context.Context, gap time.Duration) error {
	g.mu.Lock()
	wait := gap - time.Since(g.last)
	if wait < 0 {
		wait = 0
	}
	g.last = time.Now().Add(wait)
	g.mu.Unlock()
	if wait == 0 {
		return ctx.Err()
	}
	return sleepCtx(ctx, wait)
}

var enrichStartGate startGate

func runIDWorkers(ctx context.Context, ids []int, workers int, gapFn func() time.Duration, fetch func(context.Context, int) error, onDone func(id int, err error)) {
	if len(ids) == 0 {
		return
	}
	if workers < 1 {
		workers = 1
	}
	jobs := make(chan int, len(ids))
	for _, id := range ids {
		jobs <- id
	}
	close(jobs)

	var outMu sync.Mutex
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for id := range jobs {
				if ctx.Err() != nil {
					continue
				}
				if err := enrichStartGate.wait(ctx, gapFn()); err != nil {
					continue
				}
				err := fetch(ctx, id)
				outMu.Lock()
				onDone(id, err)
				outMu.Unlock()
			}
		}()
	}
	wg.Wait()
}

func failReasonOf(err error) string {
	if err == nil {
		return "无数据"
	}
	if isRateLimited(err) {
		return "接口限流"
	}
	if errors.Is(err, ErrTimeout) {
		return "请求超时"
	}
	if errors.Is(err, ErrHTTP) {
		s := err.Error()
		if i := strings.LastIndex(s, " "); i >= 0 {
			code := strings.TrimSpace(s[i+1:])
			if code != "" {
				return "HTTP " + code + " 错误"
			}
		}
		return "HTTP 错误"
	}
	if isNetworkAbort(err) {
		return "网络连接失败"
	}
	return "获取失败"
}

func storeReachable() bool {
	return httpx.CheckStore()
}

func storeBlockWarn() string {
	if storeReachable() {
		return ""
	}
	return httpx.StoreUnreachableMsg
}

func summarizeCounts(ok, region, nodata, fail int) string {
	out := fmt.Sprintf("补全完成：成功%d个，区域限制%d个，无数据%d个", ok, region, nodata)
	if fail > 0 {
		out += fmt.Sprintf("，失败%d个", fail)
	}
	return out
}

func (c *Client) summarizeStore(appIDs []int, cc string) string {
	ok, region, nodata, fail := 0, 0, 0, 0
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		item, exists := c.details[detailKey(id, cc)]
		if !exists || item.Pending {
			fail++
			continue
		}
		if !item.PriceFailed && !item.Unsupported {
			ok++
			continue
		}
		switch item.FailKind {
		case FailKindRegion:
			region++
		case FailKindNoData:
			nodata++
		default:
			if item.Unsupported {
				nodata++
			} else {
				fail++
			}
		}
	}
	return summarizeCounts(ok, region, nodata, fail)
}

func (c *Client) summarizeGenres(appIDs []int) string {
	ok, region, nodata, fail := 0, 0, 0, 0
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for _, id := range appIDs {
		item, exists := c.genres[id]
		if !exists {
			fail++
			continue
		}
		if !item.Failed && len(item.Genres) > 0 {
			ok++
			continue
		}
		switch item.FailKind {
		case FailKindRegion:
			region++
		case FailKindNoData:
			nodata++
		default:
			if item.FailReason == "无数据" {
				nodata++
			} else {
				fail++
			}
		}
	}
	return summarizeCounts(ok, region, nodata, fail)
}

func (c *Client) summarizeReviews(appIDs []int, cc string) string {
	ok, region, nodata, fail := 0, 0, 0, 0
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		item, exists := c.reviews[detailKey(id, cc)]
		if !exists || item.Pending {
			fail++
			continue
		}
		if item.FailKind == FailKindRegion {
			region++
			continue
		}
		if item.FailKind == FailKindNoData {
			nodata++
			continue
		}
		if item.ReviewFailed {
			fail++
			continue
		}
		if item.ReviewScore == "无评测数据" {
			nodata++
			continue
		}
		ok++
	}
	return summarizeCounts(ok, region, nodata, fail)
}

func (c *Client) replaceStoreCtx() context.Context {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.storeCancel != nil {
		c.storeCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.storeCancel = cancel
	return ctx
}

func (c *Client) replaceReviewCtx() context.Context {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.reviewCancel != nil {
		c.reviewCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.reviewCancel = cancel
	return ctx
}

func (c *Client) replaceWishlistCtx() context.Context {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.wishlistCancel != nil {
		c.wishlistCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.wishlistCancel = cancel
	return ctx
}

func (c *Client) CancelStoreEnrich() {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.storeCancel != nil {
		c.storeCancel()
	}
}

func (c *Client) CancelWishlistEnrich() {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.wishlistCancel != nil {
		c.wishlistCancel()
	}
}

func (c *Client) CancelReviewEnrich() {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.reviewCancel != nil {
		c.reviewCancel()
	}
}

func (c *Client) replaceGenreCtx() context.Context {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.genreCancel != nil {
		c.genreCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.genreCancel = cancel
	return ctx
}

func (c *Client) CancelGenreEnrich() {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.genreCancel != nil {
		c.genreCancel()
	}
}

func (c *Client) ReplaceCompareCtx(kind string) context.Context {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if c.compareCancel == nil {
		c.compareCancel = map[string]context.CancelFunc{}
	}
	if fn := c.compareCancel[kind]; fn != nil {
		fn()
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.compareCancel[kind] = cancel
	return ctx
}

func (c *Client) CancelCompare(kind string) {
	c.cancelMu.Lock()
	defer c.cancelMu.Unlock()
	if fn := c.compareCancel[kind]; fn != nil {
		fn()
	}
}

func abortCompare(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}

func (c *Client) storeGap() time.Duration {
	if c.stretchStore.Load() {
		return enrichSlowGap
	}
	return enrichBatchGap
}

func (c *Client) reviewGap() time.Duration {
	if c.stretchReview.Load() {
		return enrichSlowGap
	}
	return enrichBatchGap
}

func (c *Client) genreGap() time.Duration {
	if c.stretchGenre.Load() {
		return enrichSlowGap
	}
	return enrichBatchGap
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func isRateLimited(err error) bool {
	return err != nil && errors.Is(err, ErrRateLimited)
}

func isCanceled(err error) bool {
	return err != nil && errors.Is(err, context.Canceled)
}

func isNetworkAbort(err error) bool {
	if err == nil || isRateLimited(err) || isCanceled(err) || errors.Is(err, ErrTimeout) || errors.Is(err, ErrHTTP) {
		return false
	}
	return errors.Is(err, ErrNetwork)
}
