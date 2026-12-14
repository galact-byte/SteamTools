package steam

import (
	"encoding/json"
	"strings"
	"testing"
)

func humblePageHTML(t *testing.T, chunks ...string) []byte {
	t.Helper()
	var page strings.Builder
	for _, chunk := range chunks {
		data, err := json.Marshal(chunk)
		if err != nil {
			t.Fatal(err)
		}
		page.WriteString(`<script>self.__next_f.push([1,` + string(data) + `])</script>`)
	}
	return []byte(page.String())
}

func TestHumbleGameFeedAcrossScripts(t *testing.T) {
	body := humblePageHTML(t, `51:["$","$L81",null,{"feedItems":[
		{"value":{"category":"games","productType":"humble-bundle","productKey":"pack","url":"/games/pack","title":"A & `, `B","thumbnail":"https://hb-prd.imgix.net/pack.jpg","endDate":"2026-12-15T05:00:00.000Z","numSold":null,"includedItemTitles":["One","Two"]}},
		{"value":{"category":"games","productType":"humble-bundle","productKey":"pack","url":"/games/pack","title":"Duplicate"}},
		{"value":{"category":"games","productType":"humble-bundle","url":"/games/../other","title":"Invalid"}},
		{"value":{"category":"books","url":"/books/read","title":"Books"}}
	]}]`)
	items := parseHumbleListPage(body)
	if len(items) != 1 {
		t.Fatalf("unexpected feed: %+v", items)
	}
	b := items[0]
	if b.Name != "A & B" || b.MachineName != "pack" || b.URL != "https://www.humblebundle.com/games/pack" || b.Image != "https://hb-prd.imgix.net/pack.jpg" || b.EndAt != "2026-12-15T05:00:00.000Z" || strings.Join(b.Highlights, ",") != "One,Two" {
		t.Fatalf("incomplete bundle: %+v", b)
	}
}

func TestHumbleTierReferencesUseSourceOrderBeforeSorting(t *testing.T) {
	body := humblePageHTML(t, `f:["$","$L65",null,{"bundlePage":{"slug":"pack","title":"Pack","bundleType":"games","endDate":"2026-12-15T05:00:00.000Z","value":{"amount":44.99,"currencyCode":"USD"},"tiers":[
		{"id":"2","price":{"amount":15,"currencyCode":"USD"},"bundleItems":[{"key":"two","title":"Two"},{"key":"one","title":"One"}]},
		{"id":"1","price":{"amount":5.5,"currencyCode":"USD"},"bundleItems":["$f:props:bundlePage:tiers:0:bundleItems:1"]}
	]}}]
	72:["$","$L75",null,{"bundlePage":"$f:props:bundlePage"}]`)
	got, ok := parseHumbleDetailPage(body, "/games/pack")
	if !ok || got.Name != "Pack" || got.MinPrice != "$5.50" || got.MSRP != "$44.99" || got.EndAt != "2026-12-15T05:00:00.000Z" || len(got.Tiers) != 2 {
		t.Fatalf("unexpected detail: %+v", got)
	}
	lo, hi := got.Tiers[0], got.Tiers[1]
	if lo.ID != "1" || lo.Currency != "USD" || lo.Price != "$5.50" || len(lo.Items) != 1 || lo.Items[0].Name != "One" || hi.Price != "$15.00" || len(hi.Items) != 1 || hi.Items[0].Name != "Two" {
		t.Fatalf("incorrect incremental tier contents: %+v", got.Tiers)
	}
}

func TestHumbleInvalidPagesAreNotCacheable(t *testing.T) {
	for _, body := range [][]byte{
		[]byte(`<html>unavailable</html>`),
		humblePageHTML(t, `51:{"feedItems":[`),
		humblePageHTML(t, `51:{"feedItems":[]}`),
	} {
		if items := parseHumbleListPage(body); len(items) != 0 {
			t.Fatalf("invalid feed returned items: %+v", items)
		}
	}
	const valid = `f:{"bundlePage":{"slug":"pack","title":"Pack","bundleType":"games","tiers":[{"id":"1","price":{"amount":5,"currencyCode":"USD"},"bundleItems":[{"key":"one","title":"One"}]}]}}`
	broken := strings.Replace(string(humblePageHTML(t, valid)), `])</script>`, `</script>`, 1)
	if _, ok := parseHumbleDetailPage([]byte(broken), "/games/pack"); ok {
		t.Error("accepted a truncated script")
	}
	for name, data := range map[string]string{
		"mismatched slug": strings.Replace(valid, `"pack"`, `"other"`, 1),
		"missing price":   strings.Replace(valid, `"amount":5,`, "", 1),
		"missing game":    strings.Replace(valid, `"title":"One"`, `"title":""`, 1),
		"bad item index":  strings.Replace(valid, `{"key":"one","title":"One"}`, `"$f:props:bundlePage:tiers:0:bundleItems:12"`, 1),
		"bad tier index":  strings.Replace(valid, `{"key":"one","title":"One"}`, `"$f:props:bundlePage:tiers:4:bundleItems:0"`, 1),
		"self reference":  strings.Replace(valid, `{"key":"one","title":"One"}`, `"$f:props:bundlePage:tiers:0:bundleItems:0"`, 1),
	} {
		if detail, ok := parseHumbleDetailPage(humblePageHTML(t, data), "/games/pack"); ok {
			t.Errorf("%s returned a partial detail: %+v", name, detail)
		}
	}
}

func TestHumbleLegacyPages(t *testing.T) {
	list := []byte(`<script id="landingPage-json-data">{"data":{"games":{"mosaic":[{"products":[{"tile_name":"Legacy","product_url":"/games/legacy"}]}]}}}</script>`)
	if items := parseHumbleListPage(list); len(items) != 1 || items[0].Path != "/games/legacy" {
		t.Fatalf("legacy feed: %+v", items)
	}
	body := []byte(`<script id="webpack-bundle-page-data">{"bundleData":{"basic_data":{"human_name":"Legacy"},"tier_order":["1"],"tier_pricing_data":{"1":{"price|money":{"amount":8,"currency":"EUR"}}},"tier_display_data":{"1":{"tier_item_machine_names":["game"]}},"tier_item_data":{"game":{"human_name":"Game"}}}}</script>`)
	detail, ok := parseHumbleDetailPage(body, "/games/legacy")
	if !ok || len(detail.Tiers) != 1 || detail.Tiers[0].Price != "€8.00" || len(detail.Tiers[0].Items) != 1 || detail.Tiers[0].Items[0].Name != "Game" {
		t.Fatalf("legacy detail: %+v", detail)
	}
}
