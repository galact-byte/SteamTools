package steam

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"SteamTools/internal/httpx"
)

const (
	enrichBatchSize   = 3
	enrichBatchGap    = 1500 * time.Millisecond
	enrichRetryWait   = 2 * time.Second
	enrichMaxRetries  = 2
	enrichSlowGap     = 3 * time.Second
	enrichSlowAfter   = 3
	enrichWorkers     = 2
	enrichWorkerGap   = 600 * time.Millisecond
	storeWorkers      = 1
	storeWorkerGap    = 900 * time.Millisecond
	storeSlowGap      = 12 * time.Second
	store429Wait      = 8 * time.Second
	storeRateAbort    = 3
	storeRateLimitMsg = "接口限流，已停止本轮补全，已有缓存仍可用。请稍后再补缺口"
)

func noteJobRateLimit(hits *atomic.Int32, stopped *atomic.Bool, stop context.CancelFunc, err error) {
	if err == nil {
		hits.Store(0)
		return
	}
	if !isRateLimited(err) {
		return
	}
	if hits.Add(1) >= storeRateAbort {
		stopped.Store(true)
		if stop != nil {
			stop()
		}
	}
}

type enrichPace struct {
	mu          sync.Mutex
	consecutive int
	success     int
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

func (p *enrichPace) noteSuccess() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.consecutive = 0
	p.success++
	if p.success < enrichSlowAfter {
		return false
	}
	was := p.slow
	p.slow = false
	p.success = 0
	return was
}

func (p *enrichPace) noteTransientFail() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.success = 0
	p.consecutive++
	if p.consecutive >= enrichSlowAfter {
		p.slow = true
	}
}

func (p *enrichPace) noteRateLimited() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.slow = true
	p.success = 0
	p.consecutive = 0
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

var (
	storeStartGate  startGate
	reviewStartGate startGate
	genreStartGate  startGate
)

func enrichGate(kind string) *startGate {
	switch kind {
	case "review":
		return &reviewStartGate
	case "genre":
		return &genreStartGate
	default:
		return &storeStartGate
	}
}

func isPaceTransient(err error) bool {
	if err == nil || isCanceled(err) || isRateLimited(err) {
		return false
	}
	return errors.Is(err, ErrTimeout) || isNetworkAbort(err) || errors.Is(err, ErrHTTP)
}

func applyJobPace(pace *enrichPace, stretch *atomic.Bool, err error) {
	if isCanceled(err) {
		return
	}
	if isRateLimited(err) {
		stretch.Store(true)
		pace.noteRateLimited()
		return
	}
	if isPaceTransient(err) {
		pace.noteTransientFail()
		return
	}
	if pace.noteSuccess() {
		stretch.Store(false)
	}
}

func runIDWorkers(ctx context.Context, ids []int, workers int, gate *startGate, gapFn func() time.Duration, fetch func(context.Context, int) error, onDone func(id int, err error)) {
	if len(ids) == 0 {
		return
	}
	if workers < 1 {
		workers = 1
	}
	if gate == nil {
		gate = enrichGate("store")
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
				if err := gate.wait(ctx, gapFn()); err != nil {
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

func (c *Client) bindStoreCancel(parent context.Context) context.Context {
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithCancel(parent)
	c.cancelMu.Lock()
	if c.storeCancel != nil {
		c.storeCancel()
	}
	c.storeCancel = cancel
	c.cancelMu.Unlock()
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
	if fn := c.compareCancel[kind]; fn != nil {
		fn()
	}
	c.cancelMu.Unlock()
	if kind == "library" || kind == "wishlist" {
		c.CancelStoreEnrich()
		c.CancelWishlistEnrich()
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
		return storeSlowGap
	}
	return storeWorkerGap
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
