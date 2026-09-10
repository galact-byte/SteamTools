package wallhaven

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"SteamTools/internal/httpx"
)

const MaxQueryLen = 120

var (
	ErrInvalidCategory = errors.New("无效的壁纸分类")
	ErrQueryTooLong    = errors.New("关键词过长")
	ErrNotImage        = errors.New("响应不是图片")
	ErrTooLarge        = errors.New("图片超过大小限制")
)

type SearchOptions struct {
	Query    string `json:"query"`
	Category string `json:"category"`
	Page     int    `json:"page"`
}
type Item struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	ImageURL string `json:"imageURL"`
	ThumbURL string `json:"thumbURL"`
	FileType string `json:"fileType"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	FileSize int64  `json:"fileSize"`
}

type SearchResult struct {
	Items    []Item `json:"items"`
	Page     int    `json:"page"`
	LastPage int    `json:"lastPage"`
	Total    int    `json:"total"`
}
type Client struct {
	BaseURL  string
	Do       func(*http.Request) (*http.Response, error)
	AllowURL func(*url.URL) error
	MaxBytes int64
}

func New() *Client {
	c := &Client{BaseURL: "https://wallhaven.cc", AllowURL: DefaultAllowURL, MaxBytes: 16 << 20}
	c.Do = func(req *http.Request) (*http.Response, error) {
		client := *httpx.Client()
		client.CheckRedirect = func(next *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("壁纸重定向次数过多")
			}
			return c.AllowURL(next.URL)
		}
		return client.Do(req)
	}
	return c
}

// 只重试明确的临时网关状态，不掩盖鉴权、限流、校验或代理配置错误。
func (c *Client) request(req *http.Request) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		if err := req.Context().Err(); err != nil {
			return nil, err
		}
		resp, err := c.Do(req.Clone(req.Context()))
		if err != nil {
			return resp, err
		}
		transient := resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504
		if !transient || attempt == 2 || resp.Header.Get("Retry-After") != "" {
			return resp, nil
		}
		resp.Body.Close()
		timer := time.NewTimer(time.Duration(attempt+1) * 500 * time.Millisecond)
		select {
		case <-req.Context().Done():
			timer.Stop()
			return nil, req.Context().Err()
		case <-timer.C:
		}
	}
}

func DefaultAllowURL(u *url.URL) error {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return errors.New("不允许的壁纸地址")
	}
	switch strings.ToLower(u.Hostname()) {
	case "wallhaven.cc", "w.wallhaven.cc", "th.wallhaven.cc":
		return nil
	}
	return errors.New("不允许的壁纸地址")
}
func (c *Client) Search(ctx context.Context, o SearchOptions) (SearchResult, error) {
	if len([]rune(o.Query)) > MaxQueryLen {
		return SearchResult{}, ErrQueryTooLong
	}
	cats := map[string]string{"": "111", "all": "111", "general": "100", "anime": "010", "people": "001"}
	cat, ok := cats[strings.ToLower(o.Category)]
	if !ok {
		return SearchResult{}, ErrInvalidCategory
	}
	p := o.Page
	if p < 1 {
		p = 1
	}
	u, err := url.Parse(strings.TrimRight(c.BaseURL, "/") + "/api/v1/search")
	if err != nil {
		return SearchResult{}, err
	}
	q := u.Query()
	q.Set("categories", cat)
	q.Set("purity", "100")
	q.Set("page", strconv.Itoa(p))
	if o.Query != "" {
		q.Set("q", o.Query)
		q.Set("sorting", "relevance")
	} else {
		q.Set("sorting", "toplist")
		q.Set("topRange", "1M")
	}
	u.RawQuery = q.Encode()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	req.Header.Set("User-Agent", "SteamTools/1.0")
	resp, err := c.request(req)
	if err != nil {
		return SearchResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return SearchResult{}, fmt.Errorf("Wallhaven HTTP %d", resp.StatusCode)
	}
	var v struct {
		Data []struct {
			ID, URL, Path string
			Thumbs        struct {
				Small string `json:"small"`
			} `json:"thumbs"`
			DimensionX int    `json:"dimension_x"`
			DimensionY int    `json:"dimension_y"`
			FileType   string `json:"file_type"`
			FileSize   int64  `json:"file_size"`
		} `json:"data"`
		Meta struct {
			CurrentPage int `json:"current_page"`
			LastPage    int `json:"last_page"`
			Total       int `json:"total"`
		} `json:"meta"`
	}
	if err = json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&v); err != nil {
		return SearchResult{}, err
	}
	r := SearchResult{Page: v.Meta.CurrentPage, LastPage: v.Meta.LastPage, Total: v.Meta.Total}
	for _, x := range v.Data {
		r.Items = append(r.Items, Item{x.ID, x.URL, x.Path, x.Thumbs.Small, x.FileType, x.DimensionX, x.DimensionY, x.FileSize})
	}
	return r, nil
}
func (c *Client) FetchImage(ctx context.Context, raw string) ([]byte, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if err = c.AllowURL(u); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SteamTools/1.0")
	resp, err := c.request(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("Wallhaven HTTP %d", resp.StatusCode)
	}
	if !strings.HasPrefix(resp.Header.Get("Content-Type"), "image/") {
		return nil, ErrNotImage
	}
	max := c.MaxBytes
	if max <= 0 {
		max = 16 << 20
	}
	if resp.ContentLength > max {
		return nil, ErrTooLarge
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if int64(len(b)) > max {
		return nil, ErrTooLarge
	}
	return b, err
}
