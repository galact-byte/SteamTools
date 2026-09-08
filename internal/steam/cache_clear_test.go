package steam

import "testing"

func TestIsWishlistPriceKey(t *testing.T) {
	if !isWishlistPriceKey("730:WL-CN", "WL-CN") {
		t.Fatal("wishlist key")
	}
	if isWishlistPriceKey("730:CN", "CN") {
		t.Fatal("store key")
	}
}
