package steam

import (
	"context"
	"testing"

	"SteamTools/internal/models"
)

func TestEnsureWishlistComparePricesUsesCache(t *testing.T) {
	c := NewClient()
	c.details[detailKey(570, "CN")] = models.AppDetailItem{
		AppID: 570, Price: "¥48.00", PriceCents: 4800, Currency: "CNY",
	}
	sid := "76561198000000000"
	got, warn := c.ensureWishlistComparePrices(
		context.Background(),
		map[int]bool{570: true},
		[]string{sid},
		map[string]string{sid: "CN"},
		nil,
	)
	if warn != "" {
		t.Fatalf("warn=%q", warn)
	}
	d, ok := lookupCCPrice(got, "CN", 570)
	if !ok || d.PriceCents != 4800 {
		t.Fatalf("cache miss: ok=%v %+v", ok, d)
	}
}

func TestBuildWishlistRowCopiesPrice(t *testing.T) {
	prices := map[string]map[int]models.AppDetailItem{
		"CN": {10: {
			AppID: 10, Price: "¥21", PriceCents: 2100, Currency: "CNY",
			DiscountPercent: 30, IsDiscounted: true,
		}},
	}
	libs := map[string]map[int]models.WishlistItem{
		"a": {10: {AppID: 10, Name: "Game"}},
		"b": {10: {AppID: 10, Name: "Game"}},
	}
	row := buildWishlistRow(10, "Game", []string{"a", "b"}, libs, prices, map[string]string{"a": "CN", "b": "CN"})
	if row.PriceCents != 2100 || row.DiscountPercent != 30 || row.Price != "¥21" {
		t.Fatalf("row=%+v", row)
	}
	if len(row.Cells) != 2 || row.Cells[0].PriceCents != 2100 {
		t.Fatalf("cells=%+v", row.Cells)
	}
}
