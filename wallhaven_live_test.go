package main

import (
	"SteamTools/internal/wallhaven"
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
)

// 手动联网诊断，不修改账号、壁纸或代理配置。
func TestWallhavenLiveThumbnail(t *testing.T) {
	if os.Getenv("STEAMTOOLS_LIVE_WALLHAVEN") != "1" {
		t.Skip("显式启用才访问真实 Wallhaven")
	}
	result, err := wallhaven.New().Search(context.Background(), wallhaven.SearchOptions{Page: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Items) == 0 {
		t.Fatal("真实搜索无结果")
	}
	item := result.Items[0]
	req := httptest.NewRequest(http.MethodGet, "/__wallhaven/thumbnail/"+item.ID+"?url="+url.QueryEscape(item.ThumbURL), nil)
	out := httptest.NewRecorder()
	wallpaperMiddleware(http.NotFoundHandler()).ServeHTTP(out, req)
	t.Logf("id=%s status=%d type=%s bytes=%d", item.ID, out.Code, out.Header().Get("Content-Type"), out.Body.Len())
	if out.Code != http.StatusOK {
		t.Fatal(out.Body.String())
	}
	if http.DetectContentType(out.Body.Bytes()) != "image/jpeg" && http.DetectContentType(out.Body.Bytes()) != "image/png" {
		t.Fatalf("不是可识别缩略图: %s", http.DetectContentType(out.Body.Bytes()))
	}
}
