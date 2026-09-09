package settings

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// 壁纸相关限制。原图原样落盘，不做压缩或降采样，因此需要一个体积上限兜底。
const (
	MaxWallpaperBytes = 16 << 20 // 16 MiB
	MaxWallpaperBlur  = 20       // px
	minPanelAlpha     = 0.15
)

var (
	ErrUnsupportedImage  = errors.New("只支持 PNG / JPEG / WebP 静态图片")
	ErrAnimatedImage     = errors.New("不支持动图：动画壁纸会让界面明显卡顿")
	ErrWallpaperTooLarge = errors.New("图片超过 16 MB，请换一张")
)

// WallpaperSettings 是工作区背景的全部可持久化状态。
// 图片本身单独落盘，这里只记文件名 + 时间戳（用于破 WebView 缓存）。
type WallpaperSettings struct {
	Enabled  bool    `json:"enabled"`
	File     string  `json:"file,omitempty"`
	Stamp    int64   `json:"stamp,omitempty"`
	Mask     float64 `json:"mask"`
	Blur     int     `json:"blur"`
	Panel    float64 `json:"panel"`
	FillMode string  `json:"fillMode"`
}

// DefaultWallpaperSettings 与 Codeg 的观感基线保持一致。
func DefaultWallpaperSettings() WallpaperSettings {
	return WallpaperSettings{
		Mask:     0.70,
		Blur:     0,
		Panel:    0.62,
		FillMode: "cover",
	}
}

func wallpaperConfigPath() string {
	return filepath.Join(ConfigDir(), "wallpaper.json")
}

// LoadWallpaper 永不失败：文件缺失或损坏时回落默认值，
// 壁纸只是外观增强，不该因为一个坏文件挡住整个界面。
func LoadWallpaper() WallpaperSettings {
	mu.Lock()
	defer mu.Unlock()
	return loadWallpaperLocked()
}

func loadWallpaperLocked() WallpaperSettings {
	s := DefaultWallpaperSettings()
	data, err := os.ReadFile(wallpaperConfigPath())
	if err != nil {
		return s
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return DefaultWallpaperSettings()
	}
	normalizeWallpaper(&s)
	return s
}

// SaveWallpaper 写入前统一夹取，避免前端传入越界值把界面调成不可用状态。
func SaveWallpaper(s WallpaperSettings) error {
	mu.Lock()
	defer mu.Unlock()
	return saveWallpaperLocked(s)
}

func saveWallpaperLocked(s WallpaperSettings) error {
	normalizeWallpaper(&s)
	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(wallpaperConfigPath(), data, 0o600)
}

func normalizeWallpaper(s *WallpaperSettings) {
	s.Mask = clampFloat(s.Mask, 0, 1)
	s.Panel = clampFloat(s.Panel, minPanelAlpha, 1)
	if s.Blur < 0 {
		s.Blur = 0
	}
	if s.Blur > MaxWallpaperBlur {
		s.Blur = MaxWallpaperBlur
	}
	switch s.FillMode {
	case "cover", "contain", "center", "tile":
	default:
		s.FillMode = "cover"
	}
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// WallpaperImagePath 返回当前壁纸图片的绝对路径，未设置时返回空串。
func WallpaperImagePath() string {
	mu.Lock()
	defer mu.Unlock()
	s := loadWallpaperLocked()
	if s.File == "" {
		return ""
	}
	return filepath.Join(ConfigDir(), s.File)
}

// SaveWallpaperImage 校验并原样落盘，返回更新后的设置。
func SaveWallpaperImage(data []byte) (WallpaperSettings, error) {
	if len(data) > MaxWallpaperBytes {
		return WallpaperSettings{}, ErrWallpaperTooLarge
	}
	ext, err := DetectImageKind(data)
	if err != nil {
		return WallpaperSettings{}, err
	}

	mu.Lock()
	defer mu.Unlock()

	dir := ConfigDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return WallpaperSettings{}, err
	}
	name := "wallpaper" + ext
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
		return WallpaperSettings{}, err
	}
	removeOtherWallpaperFiles(dir, name)

	s := loadWallpaperLocked()
	s.File = name
	s.Stamp = time.Now().UnixMilli()
	s.Enabled = true
	if err := saveWallpaperLocked(s); err != nil {
		return WallpaperSettings{}, err
	}
	return s, nil
}

// ClearWallpaper 删除图片但保留用户调好的遮罩/模糊/面板参数。
func ClearWallpaper() error {
	mu.Lock()
	defer mu.Unlock()

	dir := ConfigDir()
	removeOtherWallpaperFiles(dir, "")

	s := loadWallpaperLocked()
	s.File = ""
	s.Stamp = 0
	s.Enabled = false
	return saveWallpaperLocked(s)
}

// removeOtherWallpaperFiles 清掉除 keep 之外的壁纸文件，避免换格式后残留占盘。
func removeOtherWallpaperFiles(dir, keep string) {
	for _, ext := range []string{".png", ".jpg", ".webp"} {
		name := "wallpaper" + ext
		if name == keep {
			continue
		}
		_ = os.Remove(filepath.Join(dir, name))
	}
}

// DetectImageKind 按文件头判断格式并返回落盘扩展名。
// 只认 PNG / JPEG / WebP 静态图；GIF、APNG、动画 WebP 一律拒绝——
// WebView2 上全屏动图每帧都会重绘背景层并连累所有 backdrop-filter 面板。
func DetectImageKind(data []byte) (string, error) {
	switch {
	case bytes.HasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		if pngHasAnimation(data) {
			return "", ErrAnimatedImage
		}
		return ".png", nil
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return ".jpg", nil
	case bytes.HasPrefix(data, []byte("GIF87a")), bytes.HasPrefix(data, []byte("GIF89a")):
		return "", ErrAnimatedImage
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return detectWebP(data)
	}
	return "", ErrUnsupportedImage
}

// pngHasAnimation 找 IDAT 之前的 acTL chunk：这是 APNG 的判定依据，
// 出现在 IDAT 之后的同名 chunk 不合法，按静态图处理。
func pngHasAnimation(data []byte) bool {
	off := 8
	for off+8 <= len(data) {
		length := int(binary.BigEndian.Uint32(data[off : off+4]))
		if length < 0 {
			return false
		}
		typ := string(data[off+4 : off+8])
		switch typ {
		case "acTL":
			return true
		case "IDAT":
			return false
		}
		next := off + 12 + length
		if next <= off || next > len(data) {
			return false
		}
		off = next
	}
	return false
}

func detectWebP(data []byte) (string, error) {
	if len(data) < 16 {
		return "", ErrUnsupportedImage
	}
	switch string(data[12:16]) {
	case "VP8 ", "VP8L":
		return ".webp", nil
	case "VP8X":
		// VP8X chunk：4B 标识 + 4B 长度 + 1B 标志位，bit1 表示带动画帧。
		if len(data) < 21 {
			return "", ErrUnsupportedImage
		}
		if data[20]&0x02 != 0 {
			return "", ErrAnimatedImage
		}
		return ".webp", nil
	}
	return "", ErrUnsupportedImage
}
