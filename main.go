package main

import (
	"embed"
	"net/http"
	"os"
	"strings"

	"SteamTools/internal/settings"
	"SteamTools/internal/wallhaven"
	"context"
	"fmt"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "SteamTools - Steam 查询",
		Width:     1920,
		Height:    1080,
		MinWidth:  900,
		MinHeight: 600,
		AssetServer: &assetserver.Options{
			Assets:     assets,
			Middleware: wallpaperMiddleware,
		},
		BackgroundColour: &options.RGBA{R: 245, G: 247, B: 250, A: 1},
		OnStartup:        app.startup,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

// wallpaperMiddleware 把用户壁纸当作静态资源供给 WebView。
// 走 HTTP 而不是 base64 data URL：大图转 base64 会撑爆前端内存，
// 且每次主题切换都要重新解码。
func wallhavenMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/__wallhaven/thumbnail/") {
			next.ServeHTTP(w, r)
			return
		}
		id := strings.TrimPrefix(r.URL.Path, "/__wallhaven/thumbnail/")
		if id == "" || strings.ContainsAny(id, "/\\") || strings.Contains(id, "..") {
			http.Error(w, "无效的壁纸 ID", http.StatusBadRequest)
			return
		}
		raw := r.URL.Query().Get("url")
		if raw == "" {
			http.Error(w, "缺少壁纸地址", http.StatusBadRequest)
			return
		}
		data, err := wallhaven.New().FetchImage(context.Background(), raw)
		if err != nil {
			http.Error(w, fmt.Sprintf("壁纸加载失败: %v", err), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", http.DetectContentType(data))
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(data)
	})
}

func wallpaperMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/__wallhaven/thumbnail/") {
			wallhavenMiddleware(next).ServeHTTP(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/__wallpaper") {
			next.ServeHTTP(w, r)
			return
		}
		path := settings.WallpaperImagePath()
		if path == "" {
			http.NotFound(w, r)
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		switch {
		case strings.HasSuffix(path, ".png"):
			w.Header().Set("Content-Type", "image/png")
		case strings.HasSuffix(path, ".webp"):
			w.Header().Set("Content-Type", "image/webp")
		default:
			w.Header().Set("Content-Type", "image/jpeg")
		}
		// URL 上带 stamp 查询参数破缓存，因此这里可以放心长缓存。
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		_, _ = w.Write(data)
	})
}
