package steam

import "testing"

func TestSmisNetPriceHangMatchesSite(t *testing.T) {
	got := smisNetPrice(0.41, 0.71, 0.7193, 0)
	if got < 0.569 || got > 0.571 {
		t.Fatalf("hang net = %v, want ≈ 0.57", got)
	}
}

func TestSmisNetPriceCashUsesSteamTimesRatio(t *testing.T) {
	got := smisNetPrice(60, 100, 0.59, 2)
	if got < 58.9 || got > 59.1 {
		t.Fatalf("cash net = %v, want 59", got)
	}
}

func TestSmisLastPageFullPageIsMaybeMore(t *testing.T) {
	if smisLastPage(smisPageSize) {
		t.Fatal("exact page size is maybe more, not last page")
	}
	if !smisLastPage(smisPageSize - 1) {
		t.Fatal("short page is last")
	}
	if !smisLastPage(0) {
		t.Fatal("empty page is last")
	}
}
