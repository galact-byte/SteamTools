package steam

import (
	"testing"

	"SteamTools/internal/models"
)

func TestBannedExpandHeaderAndLinks(t *testing.T) {
	px := bannedPrefixSet{
		F: "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/",
		V: "https://video.fastly.steamstatic.com/store_trailers/",
		M: "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/",
	}
	appID := 3767630
	header := bannedExpand("hi2:f5ad644a64ac010ea8a29ff95dcf6ecb50730308", "header_image", appID, px)
	wantHeader := "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3767630/f5ad644a64ac010ea8a29ff95dcf6ecb50730308/header_2x.jpg"
	if header != wantHeader {
		t.Fatalf("header: %s", header)
	}
	cap := bannedExpand("ci:457477c016149ba671b846176089736ae8db5af5", "capsule_image", appID, px)
	wantCap := "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3767630/457477c016149ba671b846176089736ae8db5af5/capsule_616x353.jpg"
	if cap != wantCap {
		t.Fatalf("capsule: %s", cap)
	}
	bg := bannedExpand("pb", "page_bg_image", appID, px)
	wantBg := "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3767630/page_bg_raw.jpg"
	if bg != wantBg {
		t.Fatalf("page bg: %s", bg)
	}
	if got := bannedExpand("sd", "links", appID, px); got != "https://steamdb.info/app/3767630/" {
		t.Fatalf("steamdb: %s", got)
	}
	if got := bannedExpand("sc", "links", appID, px); got != "https://steamcommunity.com/app/3767630/" {
		t.Fatalf("community: %s", got)
	}
	if got := bannedExpand("https://example.com/a", "links", appID, px); got != "https://example.com/a" {
		t.Fatalf("passthrough: %s", got)
	}
}

func TestBannedExpandScreenshotAndVideo(t *testing.T) {
	px := bannedPrefixSet{
		F: "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/",
		V: "https://video.fastly.steamstatic.com/store_trailers/",
		M: "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/",
	}
	appID := 3767630
	shot := bannedExpand("f:e8f1c52848c8b72bdae3aeb47f8d48d8fae539ee/ss_e8f1c52848c8b72bdae3aeb47f8d48d8fae539ee", "screenshots", appID, px)
	wantShot := "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3767630/e8f1c52848c8b72bdae3aeb47f8d48d8fae539ee/ss_e8f1c52848c8b72bdae3aeb47f8d48d8fae539ee.jpg"
	if shot != wantShot {
		t.Fatalf("shot: %s", shot)
	}
	vid := bannedExpand("v:1461515436/0821f2d00ab6c27e8bb362470d07216e10298f4c/1785428430", "video", appID, px)
	wantVid := "https://video.fastly.steamstatic.com/store_trailers/3767630/1461515436/0821f2d00ab6c27e8bb362470d07216e10298f4c/1785428430/dash_av1.mpd"
	if vid != wantVid {
		t.Fatalf("video: %s", vid)
	}
	long := bannedExpand("v:a/b/c/d", "video", appID, px)
	if long != "https://video.fastly.steamstatic.com/store_trailers/a/b/c/d" {
		t.Fatalf("long video: %s", long)
	}
}

func TestParseBannedGamesJSON(t *testing.T) {
	body := []byte(`{
		"prefix_img":"https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/",
		"prefix_vid":"https://video.fastly.steamstatic.com/store_trailers/",
		"games":[
			{
				"appid":3767630,
				"name":"Hifu Bouenkyo",
				"developer":"Dev",
				"publisher":"Pub",
				"links":["sd","sc"],
				"status":"unreleased",
				"notes":"note",
				"date":"2026-09-05",
				"alt_names":["秘封ぼうえんきょう"],
				"header_image":"hi2:abc",
				"capsule_image":"ci:def",
				"screenshots":["f:hash/ss_hash"],
				"video":["v:1/2/3"]
			},
			{
				"appid":0,
				"name":"No ID",
				"status":"removed",
				"date":"Before 2019"
			}
		]
	}`)
	got, err := parseBannedGamesJSON(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 || got.Unreleased != 1 || got.Removed != 1 {
		t.Fatalf("stats: %+v", got)
	}
	a := got.Items[0]
	if a.ID != "3767630" || a.AppID != 3767630 || a.Name != "Hifu Bouenkyo" {
		t.Fatalf("item: %+v", a)
	}
	if a.HeaderImage != "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/3767630/abc/header_2x.jpg" {
		t.Fatalf("header %s", a.HeaderImage)
	}
	if len(a.Links) != 2 || a.SteamURL == "" || a.SourceURL == "" {
		t.Fatalf("links %+v", a)
	}
	if len(a.AltNames) != 1 || a.AltNames[0] != "秘封ぼうえんきょう" {
		t.Fatalf("alt %+v", a.AltNames)
	}
	b := got.Items[1]
	if b.ID != "i1" || b.Status != "removed" {
		t.Fatalf("second %+v", b)
	}
}

func TestSlimBannedItems(t *testing.T) {
	in := []models.BannedGameItem{{
		ID: "1", AppID: 1, Name: "A", HeaderImage: "h", Screenshots: []string{"s"},
		Videos: []string{"v"}, Links: []string{"l"}, LibraryImage: "lib",
	}}
	out := slimBannedItems(in)
	if len(out) != 1 || out[0].HeaderImage != "h" || out[0].Name != "A" {
		t.Fatalf("slim keep: %+v", out[0])
	}
	if len(out[0].Screenshots) != 0 || len(out[0].Videos) != 0 || len(out[0].Links) != 0 || out[0].LibraryImage != "" {
		t.Fatalf("slim drop: %+v", out[0])
	}
	if len(in[0].Screenshots) != 1 {
		t.Fatal("original mutated")
	}
}

func TestFindBannedGame(t *testing.T) {
	items := []models.BannedGameItem{{ID: "10", AppID: 10, Name: "A"}, {ID: "i1", Name: "B"}}
	if it, ok := findBannedGame(items, "10"); !ok || it.Name != "A" {
		t.Fatal("by id")
	}
	if it, ok := findBannedGame(items, "i1"); !ok || it.Name != "B" {
		t.Fatal("by index id")
	}
	if _, ok := findBannedGame(items, "99"); ok {
		t.Fatal("missing")
	}
}
