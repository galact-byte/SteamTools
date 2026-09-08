package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"SteamTools/internal/httpx"
	"SteamTools/internal/models"
)

const (
	userAgent       = "SteamTools/1.0"
	storeBrowserUA  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
	minRequestGap   = 250 * time.Millisecond
	appDetailsBatch = 1 // Steam appdetails 拒绝多个 appids；并发由 enrichWorkers 承担
	summariesBatch  = 100
	reviewsBatch    = enrichBatchSize
)

type Client struct {
	reqMu          sync.Mutex
	lastReq        time.Time
	detailMu       sync.Mutex
	details        map[string]models.AppDetailItem
	reviewMu       sync.Mutex
	reviews        map[string]models.AppReviewItem
	storeJobMu     sync.Mutex
	reviewJobMu    sync.Mutex
	genreJobMu     sync.Mutex
	cancelMu       sync.Mutex
	storeCancel    context.CancelFunc
	wishlistCancel context.CancelFunc
	reviewCancel   context.CancelFunc
	genreCancel    context.CancelFunc
	compareCancel  map[string]context.CancelFunc
	stretchStore   atomic.Bool
	stretchReview  atomic.Bool
	stretchGenre   atomic.Bool
	genreMu        sync.Mutex
	genres         map[int]models.AppGenreItem
}

func NewClient() *Client {
	return &Client{
		details:       map[string]models.AppDetailItem{},
		reviews:       map[string]models.AppReviewItem{},
		genres:        map[int]models.AppGenreItem{},
		compareCancel: map[string]context.CancelFunc{},
	}
}

func (c *Client) throttle() {
	c.reqMu.Lock()
	defer c.reqMu.Unlock()
	if wait := minRequestGap - time.Since(c.lastReq); wait > 0 {
		time.Sleep(wait)
	}
	c.lastReq = time.Now()
}

func (c *Client) getJSON(rawURL string, params url.Values) ([]byte, int, error) {
	return c.getJSONWithUA(rawURL, params, userAgent, true)
}

func (c *Client) getJSONWithUA(rawURL string, params url.Values, ua string, throttle bool) ([]byte, int, error) {
	body, status, err := c.doGET(rawURL, params, ua, "application/json", throttle)
	if err != nil {
		return body, status, err
	}
	if !json.Valid(body) {
		return body, status, fmt.Errorf("响应不是有效 JSON")
	}
	return body, status, nil
}

func (c *Client) getBody(rawURL string, params url.Values, ua, accept string) ([]byte, int, error) {
	if accept == "" {
		accept = "*/*"
	}
	return c.doGET(rawURL, params, ua, accept, true)
}

func (c *Client) doGET(rawURL string, params url.Values, ua, accept string, throttle bool) ([]byte, int, error) {
	if throttle {
		c.throttle()
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, 0, wrapNet(err)
	}
	if len(params) > 0 {
		u.RawQuery = params.Encode()
	}
	req, err := http.NewRequest(http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, wrapNet(err)
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	host := strings.ToLower(u.Host)
	if strings.Contains(host, "steampowered.com") {
		req.Header.Set("Referer", "https://store.steampowered.com/")
	}
	if ua == "" {
		ua = userAgent
	}
	if strings.Contains(host, "store.steampowered.com") {
		ua = storeBrowserUA
	}
	req.Header.Set("User-Agent", ua)

	resp, err := httpx.Do(req)
	if err != nil {
		return nil, 0, wrapNet(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, wrapNet(err)
	}
	if resp.StatusCode == 429 {
		return body, resp.StatusCode, ErrRateLimited
	}
	return body, resp.StatusCode, nil
}

func wrapNet(err error) error {
	if err == nil {
		return nil
	}
	if httpx.Classify(err) == httpx.KindTimeout {
		return fmt.Errorf("%w: %v", ErrTimeout, err)
	}
	return httpx.Annotate(err, ErrNetwork)
}

func httpStatusErr(status int) error {
	return fmt.Errorf("%w %d", ErrHTTP, status)
}

func checkHTTPStatus(status int) error {
	if status == 403 {
		return ErrForbidden
	}
	if status == 429 {
		return ErrRateLimited
	}
	if status < 200 || status >= 300 {
		return httpStatusErr(status)
	}
	return nil
}

func formatUnixTime(ts int) string {
	if ts <= 0 {
		return ""
	}
	return time.Unix(int64(ts), 0).Format("2006-01-02 15:04")
}

func joinAppIDs(ids []int) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprintf("%d", id)
	}
	return strings.Join(parts, ",")
}

func joinSteamIDs(ids []string) string {
	return strings.Join(ids, ",")
}
