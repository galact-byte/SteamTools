package steam

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsWishlistPriceKey(t *testing.T) {
	if !isWishlistPriceKey("730:WL-CN", "WL-CN") {
		t.Fatal("wishlist key")
	}
	if isWishlistPriceKey("730:CN", "CN") {
		t.Fatal("store key")
	}
}

func TestCountJSONMaps(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "x.json")
	if countJSONMaps(p) != 0 {
		t.Fatal("missing file should be 0")
	}
	if err := os.WriteFile(p, []byte(`{"version":1,"pages":{"a":{}},"items":{"b":{},"c":{}}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := countJSONMaps(p); got != 3 {
		t.Fatalf("got %d", got)
	}
	if extraCacheOp(nil, p, true, true) != 3 {
		t.Fatal("clear count")
	}
	if countFilePresent(p) != 0 {
		t.Fatal("file should be gone")
	}
}
