package wallhaven

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// newTestClient 构造一个指向打桩服务器、跳过主机白名单的客户端。
func newTestClient(srv *httptest.Server) *Client {
	c := New()
	c.BaseURL = srv.URL
	c.Do = srv.Client().Do
	c.AllowURL = func(*url.URL) error { return nil }
	return c
}

const sampleSearchJSON = `{
  "data": [
    {
      "id": "lydkg2",
      "url": "https://wallhaven.cc/w/lydkg2",
      "path": "https://w.wallhaven.cc/full/ly/wallhaven-lydkg2.jpg",
      "thumbs": {
        "small": "https://th.wallhaven.cc/small/ly/lydkg2.jpg",
        "large": "https://th.wallhaven.cc/lg/ly/lydkg2.jpg"
      },
      "dimension_x": 5000,
      "dimension_y": 2237,
      "file_type": "image/jpeg",
      "file_size": 4455320
    },
    {
      "id": "abc123",
      "url": "https://wallhaven.cc/w/abc123",
      "path": "https://w.wallhaven.cc/full/ab/wallhaven-abc123.png",
      "thumbs": {"small": "https://th.wallhaven.cc/small/ab/abc123.jpg"},
      "dimension_x": 1920,
      "dimension_y": 1080,
      "file_type": "image/png",
      "file_size": 2048
    }
  ],
  "meta": {"current_page": 2, "last_page": 101, "total": 2424}
}`

func TestSearchParsesResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(sampleSearchJSON))
	}))
	defer srv.Close()

	got, err := newTestClient(srv).Search(context.Background(), SearchOptions{Page: 2})
	if err != nil {
		t.Fatalf("Search 出错: %v", err)
	}
	if got.Page != 2 || got.LastPage != 101 {
		t.Fatalf("分页解析错误: page=%d lastPage=%d", got.Page, got.LastPage)
	}
	if len(got.Items) != 2 {
		t.Fatalf("应解析出 2 条，得到 %d", len(got.Items))
	}
	first := got.Items[0]
	if first.ID != "lydkg2" {
		t.Errorf("ID 错误: %q", first.ID)
	}
	if first.ImageURL != "https://w.wallhaven.cc/full/ly/wallhaven-lydkg2.jpg" {
		t.Errorf("ImageURL 错误: %q", first.ImageURL)
	}
	if first.ThumbURL != "https://th.wallhaven.cc/small/ly/lydkg2.jpg" {
		t.Errorf("ThumbURL 应取 thumbs.small，得到 %q", first.ThumbURL)
	}
	if first.Width != 5000 || first.Height != 2237 {
		t.Errorf("尺寸错误: %dx%d", first.Width, first.Height)
	}
	if first.FileType != "image/jpeg" || first.FileSize != 4455320 {
		t.Errorf("文件信息错误: %s %d", first.FileType, first.FileSize)
	}
}

func TestSearchBuildsQueryParams(t *testing.T) {
	cases := []struct {
		name string
		opts SearchOptions
		want map[string]string
	}{
		{
			name: "无关键词默认按月度热门",
			opts: SearchOptions{Category: "all"},
			want: map[string]string{
				"categories": "111", "purity": "100",
				"sorting": "toplist", "topRange": "1M", "page": "1",
			},
		},
		{
			name: "有关键词按相关度排序",
			opts: SearchOptions{Query: "landscape", Category: "general", Page: 3},
			want: map[string]string{
				"q": "landscape", "categories": "100", "purity": "100",
				"sorting": "relevance", "page": "3",
			},
		},
		{
			name: "动漫分类",
			opts: SearchOptions{Category: "anime"},
			want: map[string]string{"categories": "010"},
		},
		{
			name: "人物分类",
			opts: SearchOptions{Category: "people"},
			want: map[string]string{"categories": "001"},
		},
		{
			name: "分类留空按全部处理",
			opts: SearchOptions{},
			want: map[string]string{"categories": "111"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var gotQuery url.Values
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.Query()
				_, _ = w.Write([]byte(`{"data":[],"meta":{"current_page":1,"last_page":1}}`))
			}))
			defer srv.Close()

			if _, err := newTestClient(srv).Search(context.Background(), tc.opts); err != nil {
				t.Fatalf("Search 出错: %v", err)
			}
			for k, want := range tc.want {
				if got := gotQuery.Get(k); got != want {
					t.Errorf("参数 %s = %q，期望 %q", k, got, want)
				}
			}
			if tc.opts.Query != "" && gotQuery.Get("topRange") != "" {
				t.Errorf("有关键词时不应带 topRange，得到 %q", gotQuery.Get("topRange"))
			}
			// purity 必须恒为 100（仅 SFW），任何情况都不允许放开
			if p := gotQuery.Get("purity"); p != "100" {
				t.Errorf("purity 必须恒为 100，得到 %q", p)
			}
		})
	}
}

func TestSearchSendsUserAgent(t *testing.T) {
	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"data":[],"meta":{"current_page":1,"last_page":1}}`))
	}))
	defer srv.Close()

	if _, err := newTestClient(srv).Search(context.Background(), SearchOptions{}); err != nil {
		t.Fatalf("Search 出错: %v", err)
	}
	if ua == "" {
		t.Fatal("必须带 User-Agent，Wallhaven 会拒绝空 UA 的请求")
	}
}

func TestSearchRejectsUnknownCategory(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("非法分类不应发出请求")
	}))
	defer srv.Close()

	_, err := newTestClient(srv).Search(context.Background(), SearchOptions{Category: "nsfw"})
	if !errors.Is(err, ErrInvalidCategory) {
		t.Fatalf("期望 ErrInvalidCategory，得到 %v", err)
	}
}

func TestSearchRejectsOverlongQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("超长关键词不应发出请求")
	}))
	defer srv.Close()

	_, err := newTestClient(srv).Search(context.Background(), SearchOptions{Query: strings.Repeat("x", MaxQueryLen+1)})
	if !errors.Is(err, ErrQueryTooLong) {
		t.Fatalf("期望 ErrQueryTooLong，得到 %v", err)
	}
}

func TestSearchReportsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	_, err := newTestClient(srv).Search(context.Background(), SearchOptions{})
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Fatalf("错误信息应包含状态码 429，得到 %v", err)
	}
}

func TestSearchReportsMalformedJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	}))
	defer srv.Close()

	if _, err := newTestClient(srv).Search(context.Background(), SearchOptions{}); err == nil {
		t.Fatal("响应不是 JSON 时应报错")
	}
}

func TestSearchClampsPage(t *testing.T) {
	var page string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page = r.URL.Query().Get("page")
		_, _ = w.Write([]byte(`{"data":[],"meta":{"current_page":1,"last_page":1}}`))
	}))
	defer srv.Close()

	if _, err := newTestClient(srv).Search(context.Background(), SearchOptions{Page: -5}); err != nil {
		t.Fatalf("Search 出错: %v", err)
	}
	if page != "1" {
		t.Fatalf("非法页码应夹到 1，得到 %q", page)
	}
}

func TestValidateURL(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		ok   bool
	}{
		{"主站 https", "https://wallhaven.cc/w/abc", true},
		{"图片子域", "https://w.wallhaven.cc/full/ly/wallhaven-lydkg2.jpg", true},
		{"缩略图子域", "https://th.wallhaven.cc/small/ly/lydkg2.jpg", true},
		{"http 明文", "http://wallhaven.cc/w/abc", false},
		{"其他站点", "https://evil.com/a.jpg", false},
		{"伪装后缀", "https://wallhaven.cc.evil.com/a.jpg", false},
		{"内嵌凭据", "https://user:pass@wallhaven.cc/a.jpg", false},
		{"无主机", "https:///a.jpg", false},
		{"非法 URL", "::not a url::", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.raw)
			if err != nil {
				if tc.ok {
					t.Fatalf("URL 应可解析: %v", err)
				}
				return
			}
			err = DefaultAllowURL(u)
			if tc.ok && err != nil {
				t.Errorf("应放行 %s，却被拒: %v", tc.raw, err)
			}
			if !tc.ok && err == nil {
				t.Errorf("应拒绝 %s，却放行了", tc.raw)
			}
		})
	}
}

func TestFetchImageReturnsBytes(t *testing.T) {
	body := []byte("\x89PNG\r\n\x1a\nfake-png-body")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(body)
	}))
	defer srv.Close()

	got, err := newTestClient(srv).FetchImage(context.Background(), srv.URL+"/a.png")
	if err != nil {
		t.Fatalf("FetchImage 出错: %v", err)
	}
	if string(got) != string(body) {
		t.Fatalf("图片内容不一致: %q", got)
	}
}

func TestFetchImageRejectsNonImageContentType(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte("<html>"))
	}))
	defer srv.Close()

	_, err := newTestClient(srv).FetchImage(context.Background(), srv.URL+"/a.png")
	if !errors.Is(err, ErrNotImage) {
		t.Fatalf("期望 ErrNotImage，得到 %v", err)
	}
}

func TestFetchImageRejectsOversize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/jpeg")
		_, _ = w.Write(make([]byte, 4096))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	c.MaxBytes = 1024
	_, err := c.FetchImage(context.Background(), srv.URL+"/big.jpg")
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("期望 ErrTooLarge，得到 %v", err)
	}
}

func TestFetchImageRejectsOversizeByContentLength(t *testing.T) {
	// 服务端声明的 Content-Length 就超限时，必须在读 body 前就拒绝
	var served bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served = true
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", "999999")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(make([]byte, 999999))
	}))
	defer srv.Close()

	c := newTestClient(srv)
	c.MaxBytes = 1024
	if _, err := c.FetchImage(context.Background(), srv.URL+"/big.jpg"); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("期望 ErrTooLarge，得到 %v", err)
	}
	if !served {
		t.Fatal("测试服务器未被调用，用例无效")
	}
}

func TestFetchImageRejectsDisallowedURL(t *testing.T) {
	c := New() // 用默认白名单
	if _, err := c.FetchImage(context.Background(), "https://evil.com/a.jpg"); err == nil {
		t.Fatal("非 wallhaven 域名必须被拒绝")
	}
}

func TestFetchImageReportsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	_, err := newTestClient(srv).FetchImage(context.Background(), srv.URL+"/missing.jpg")
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("错误信息应包含 404，得到 %v", err)
	}
}
