package settings

import (
	"bytes"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// pngBytes 造一个最小 PNG：签名 + IHDR + 可选的额外 chunk。
func pngBytes(extraChunks ...string) []byte {
	buf := bytes.NewBuffer([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	writeChunk := func(typ string, payloadLen int) {
		_ = binary.Write(buf, binary.BigEndian, uint32(payloadLen))
		buf.WriteString(typ)
		buf.Write(make([]byte, payloadLen))
		buf.Write([]byte{0, 0, 0, 0}) // CRC 占位，校验器不验 CRC
	}
	writeChunk("IHDR", 13)
	for _, c := range extraChunks {
		writeChunk(c, 8)
	}
	writeChunk("IDAT", 16)
	return buf.Bytes()
}

// webpBytes 造一个 RIFF/WEBP 容器。kind 取 "VP8 " / "VP8L" / "VP8X"；
// animated 仅对 VP8X 有意义，置位后表示动画 WebP。
func webpBytes(kind string, animated bool) []byte {
	body := bytes.NewBuffer(nil)
	body.WriteString("WEBP")
	body.WriteString(kind)
	if kind == "VP8X" {
		_ = binary.Write(body, binary.LittleEndian, uint32(10))
		var flags byte
		if animated {
			flags |= 0x02
		}
		body.WriteByte(flags)
		body.Write(make([]byte, 9))
	} else {
		_ = binary.Write(body, binary.LittleEndian, uint32(8))
		body.Write(make([]byte, 8))
	}
	out := bytes.NewBuffer([]byte("RIFF"))
	_ = binary.Write(out, binary.LittleEndian, uint32(body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func TestDetectImageKindAcceptsStaticFormats(t *testing.T) {
	cases := []struct {
		name string
		data []byte
		ext  string
	}{
		{"png", pngBytes(), ".png"},
		{"jpeg", append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 32)...), ".jpg"},
		{"webp-lossy", webpBytes("VP8 ", false), ".webp"},
		{"webp-lossless", webpBytes("VP8L", false), ".webp"},
		{"webp-extended-static", webpBytes("VP8X", false), ".webp"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ext, err := DetectImageKind(tc.data)
			if err != nil {
				t.Fatalf("期望接受 %s，得到错误 %v", tc.name, err)
			}
			if ext != tc.ext {
				t.Fatalf("扩展名不符：want %s got %s", tc.ext, ext)
			}
		})
	}
}

func TestDetectImageKindRejectsAnimated(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{"gif87a", []byte("GIF87a" + strings.Repeat("\x00", 32))},
		{"gif89a", []byte("GIF89a" + strings.Repeat("\x00", 32))},
		{"apng", pngBytes("acTL")},
		{"webp-animated", webpBytes("VP8X", true)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := DetectImageKind(tc.data); !errors.Is(err, ErrAnimatedImage) {
				t.Fatalf("期望 ErrAnimatedImage，得到 %v", err)
			}
		})
	}
}

func TestDetectImageKindRejectsUnknown(t *testing.T) {
	for _, data := range [][]byte{
		[]byte("BM" + strings.Repeat("\x00", 40)), // BMP
		[]byte("not an image at all"),
		{},
	} {
		if _, err := DetectImageKind(data); !errors.Is(err, ErrUnsupportedImage) {
			t.Fatalf("期望 ErrUnsupportedImage，得到 %v", err)
		}
	}
}

func TestDetectImageKindIgnoresTrailingChunksAfterIDAT(t *testing.T) {
	// acTL 必须出现在 IDAT 之前才是合法 APNG；之后出现的同名 chunk 不算。
	buf := bytes.NewBuffer(pngBytes())
	buf.Write([]byte{0, 0, 0, 8})
	buf.WriteString("acTL")
	buf.Write(make([]byte, 12))
	if _, err := DetectImageKind(buf.Bytes()); err != nil {
		t.Fatalf("IDAT 之后的 acTL 不应判为动图：%v", err)
	}
}

func withTempWallpaperDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	oldConfig := configPath
	configPath = filepath.Join(dir, "accounts.json")
	t.Cleanup(func() { configPath = oldConfig })
	return dir
}

func TestSaveWallpaperImageWritesFileAndStamp(t *testing.T) {
	dir := withTempWallpaperDir(t)
	data := pngBytes()

	s, err := SaveWallpaperImage(data)
	if err != nil {
		t.Fatalf("保存失败：%v", err)
	}
	if s.File != "wallpaper.png" {
		t.Fatalf("文件名不符：%s", s.File)
	}
	if s.Stamp == 0 {
		t.Fatal("Stamp 应为非零时间戳，用于破缓存")
	}
	if !s.Enabled {
		t.Fatal("设置壁纸后应自动启用")
	}
	got, err := os.ReadFile(filepath.Join(dir, "wallpaper.png"))
	if err != nil {
		t.Fatalf("落盘文件不可读：%v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatal("落盘内容应与原图逐字节一致（不得压缩）")
	}
}

func TestSaveWallpaperImageReplacesPreviousFile(t *testing.T) {
	dir := withTempWallpaperDir(t)
	if _, err := SaveWallpaperImage(pngBytes()); err != nil {
		t.Fatalf("首次保存失败：%v", err)
	}
	if _, err := SaveWallpaperImage(append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, make([]byte, 32)...)); err != nil {
		t.Fatalf("换图失败：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "wallpaper.png")); !os.IsNotExist(err) {
		t.Fatal("换成 jpg 后旧的 wallpaper.png 应被删除，避免残留占用磁盘")
	}
	if _, err := os.Stat(filepath.Join(dir, "wallpaper.jpg")); err != nil {
		t.Fatalf("新壁纸未落盘：%v", err)
	}
}

func TestSaveWallpaperImageRejectsOversize(t *testing.T) {
	withTempWallpaperDir(t)
	big := append(pngBytes(), make([]byte, MaxWallpaperBytes)...)
	if _, err := SaveWallpaperImage(big); !errors.Is(err, ErrWallpaperTooLarge) {
		t.Fatalf("期望 ErrWallpaperTooLarge，得到 %v", err)
	}
}

func TestWallpaperSettingsRoundTripWithDefaults(t *testing.T) {
	withTempWallpaperDir(t)

	def := LoadWallpaper()
	if def.Mask != 0.70 || def.Panel != 0.62 || def.FillMode != "cover" {
		t.Fatalf("默认值不符：%+v", def)
	}
	if def.Enabled || def.File != "" {
		t.Fatalf("无配置时不应启用：%+v", def)
	}

	def.Enabled = true
	def.Mask = 0.5
	def.Blur = 12
	def.Panel = 0.6
	def.FillMode = "tile"
	if err := SaveWallpaper(def); err != nil {
		t.Fatalf("保存设置失败：%v", err)
	}
	got := LoadWallpaper()
	if got.Mask != 0.5 || got.Blur != 12 || got.Panel != 0.6 || got.FillMode != "tile" || !got.Enabled {
		t.Fatalf("回读不一致：%+v", got)
	}
}

func TestSaveWallpaperClampsOutOfRangeValues(t *testing.T) {
	withTempWallpaperDir(t)
	s := LoadWallpaper()
	s.Mask = 3
	s.Blur = 999
	s.Panel = -1
	s.FillMode = "stretch"
	if err := SaveWallpaper(s); err != nil {
		t.Fatalf("保存失败：%v", err)
	}
	got := LoadWallpaper()
	if got.Mask != 1 {
		t.Fatalf("Mask 应夹到 1，得到 %v", got.Mask)
	}
	if got.Blur != MaxWallpaperBlur {
		t.Fatalf("Blur 应夹到 %d，得到 %d", MaxWallpaperBlur, got.Blur)
	}
	if got.Panel != minPanelAlpha {
		t.Fatalf("Panel 应夹到下限 %v，得到 %v", minPanelAlpha, got.Panel)
	}
	if got.FillMode != "cover" {
		t.Fatalf("非法填充方式应回落 cover，得到 %s", got.FillMode)
	}
}

func TestClearWallpaperRemovesImageButKeepsParams(t *testing.T) {
	dir := withTempWallpaperDir(t)
	if _, err := SaveWallpaperImage(pngBytes()); err != nil {
		t.Fatalf("保存失败：%v", err)
	}
	s := LoadWallpaper()
	s.Mask = 0.4
	if err := SaveWallpaper(s); err != nil {
		t.Fatalf("保存设置失败：%v", err)
	}

	if err := ClearWallpaper(); err != nil {
		t.Fatalf("清除失败：%v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "wallpaper.png")); !os.IsNotExist(err) {
		t.Fatal("清除后图片文件应被删除")
	}
	got := LoadWallpaper()
	if got.File != "" || got.Enabled {
		t.Fatalf("清除后应无壁纸：%+v", got)
	}
	if got.Mask != 0.4 {
		t.Fatalf("清除图片不应重置用户调好的参数，得到 %v", got.Mask)
	}
}

func TestWallpaperImagePathEmptyWhenUnset(t *testing.T) {
	withTempWallpaperDir(t)
	if p := WallpaperImagePath(); p != "" {
		t.Fatalf("无壁纸时路径应为空，得到 %s", p)
	}
	if _, err := SaveWallpaperImage(pngBytes()); err != nil {
		t.Fatalf("保存失败：%v", err)
	}
	if p := WallpaperImagePath(); filepath.Base(p) != "wallpaper.png" {
		t.Fatalf("路径不符：%s", p)
	}
}
