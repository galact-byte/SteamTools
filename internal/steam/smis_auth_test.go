package steam

import (
	"encoding/base64"
	"testing"
)

func TestSmisAuthHeader(t *testing.T) {
	s, err := smisAuthHeader()
	if err != nil || s == "" {
		t.Fatal(err)
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(raw) == 0 || len(raw)%16 != 0 {
		t.Fatalf("len=%d err=%v", len(raw), err)
	}
}

func TestParseSmisRows(t *testing.T) {
	raw := []byte(`[{"id":1,"appid":730,"game":"csgo","hashName":"Demo","cnName":"样品","platform":"c5","extremeRatio":0.69,"steamSellPrice":100,"c5Id":"99","c5SellPrice":60,"iconUrl":"https://g.fp.ps.netease.com/x.png"}]`)
	items := parseSmisRows(raw, 0)
	if len(items) != 1 {
		t.Fatalf("len=%d", len(items))
	}
	it := items[0]
	if it.Name != "样品" || it.Platform != "c5" || it.PlatPrice != 60 {
		t.Fatalf("%+v", it)
	}
	if it.SteamURL == "" || it.PlatURL == "" || it.Cover == "" {
		t.Fatalf("urls %+v", it)
	}
}

func TestSmisNormPlatforms(t *testing.T) {
	if got := smisNormPlatforms(nil); len(got) != 5 {
		t.Fatalf("empty fallback %v", got)
	}
	if got := smisNormPlatforms([]string{"C5", "x", "c5"}); len(got) != 1 || got[0] != "c5" {
		t.Fatalf("dedupe %v", got)
	}
}

func TestSmisPickRatioModel3(t *testing.T) {
	raw := []byte(`[{"id":1,"appid":730,"hashName":"A","platform":"buff","steamSellPrice":100,"buffBuyPrice":70,"steamToBuffByBuyRatio":0.55}]`)
	items := parseSmisRows(raw, 3)
	if len(items) != 1 || items[0].PlatPrice != 70 || items[0].Ratio != 0.55 {
		t.Fatalf("%+v", items)
	}
}
