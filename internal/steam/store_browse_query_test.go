package steam

import (
	"testing"

	"SteamTools/internal/models"
)

func TestBrowseSearchParamsOfficialFilters(t *testing.T) {
	p := browseSearchParams(models.StoreBrowseQuery{
		CC: "CN", Lang: "schinese", Start: 25, Specials: true, HideFree: true,
		Filter: "topsellers", Category1: "998",
	})
	if p.Get("specials") != "1" {
		t.Fatalf("specials=%q", p.Get("specials"))
	}
	if p.Get("hidef2p") != "1" {
		t.Fatalf("hidef2p=%q", p.Get("hidef2p"))
	}
	if p.Get("filter") != "topsellers" {
		t.Fatalf("filter=%q", p.Get("filter"))
	}
	if p.Get("start") != "25" || p.Get("count") != "50" {
		t.Fatalf("page start=%s count=%s", p.Get("start"), p.Get("count"))
	}
	if p.Get("infinite") != "1" || p.Get("json") != "1" || p.Get("ndl") != "1" || p.Get("hwtype") != "0" {
		t.Fatalf("steam flags infinite=%q json=%q ndl=%q hwtype=%q", p.Get("infinite"), p.Get("json"), p.Get("ndl"), p.Get("hwtype"))
	}
	if p.Get("hidef2p") == "" && p.Get("specials") == "" {
		t.Fatal("official discount/free flags missing")
	}
}

func TestBrowseSearchParamsOmitsIdleFlags(t *testing.T) {
	p := browseSearchParams(models.StoreBrowseQuery{CC: "CN"})
	if p.Get("specials") != "" || p.Get("hidef2p") != "" {
		t.Fatalf("idle flags set: specials=%q hidef2p=%q", p.Get("specials"), p.Get("hidef2p"))
	}
}

func TestBrowseSearchParamsMaxPriceFree(t *testing.T) {
	zero := browseSearchParams(models.StoreBrowseQuery{CC: "CN", MaxPrice: "0"})
	if zero.Get("maxprice") != "free" {
		t.Fatalf("maxprice=0 should map to free, got %q", zero.Get("maxprice"))
	}
	named := browseSearchParams(models.StoreBrowseQuery{CC: "CN", MaxPrice: "free"})
	if named.Get("maxprice") != "free" {
		t.Fatalf("maxprice=free got %q", named.Get("maxprice"))
	}
	num := browseSearchParams(models.StoreBrowseQuery{CC: "CN", MaxPrice: "70"})
	if num.Get("maxprice") != "70" {
		t.Fatalf("maxprice=70 got %q", num.Get("maxprice"))
	}
}
