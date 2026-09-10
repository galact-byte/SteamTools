package steam

import (
	"encoding/json"
	"os"
	"strings"
	"sync"

	"SteamTools/internal/models"
)

func isWishlistPriceKey(key, cc string) bool {
	if strings.HasPrefix(strings.ToUpper(cc), "WL-") {
		return true
	}
	return strings.Contains(key, ":WL-")
}

func countPriceKind(wishlist bool) int {
	n := 0
	for k, rec := range loadPriceFile().Items {
		if isWishlistPriceKey(k, rec.CC) == wishlist {
			n++
		}
	}
	return n
}

func clearPriceKind(wishlist bool) int {
	priceFileMu.Lock()
	defer priceFileMu.Unlock()
	d := loadPriceFileLocked()
	n := 0
	for k, rec := range d.Items {
		if isWishlistPriceKey(k, rec.CC) != wishlist {
			continue
		}
		delete(d.Items, k)
		n++
	}
	savePriceFileLocked(d)
	return n
}

func countFailClass() int {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	return len(d.Home) + len(d.Probe)
}

func clearFailClassFile() int {
	failClassMu.Lock()
	defer failClassMu.Unlock()
	d := loadFailClassLocked()
	n := len(d.Home) + len(d.Probe)
	saveFailClassLocked(emptyFailClassFile())
	return n
}

func clearReviewFileAll() int {
	reviewFileMu.Lock()
	defer reviewFileMu.Unlock()
	n := len(loadReviewFileLocked().Items)
	saveReviewFileLocked(emptyReviewFile())
	return n
}

func clearGenreFileAll() int {
	genreFileMu.Lock()
	defer genreFileMu.Unlock()
	n := len(loadGenreFileLocked().Items)
	saveGenreFileLocked(emptyGenreFile())
	return n
}

func (c *Client) CacheStats() models.CacheKindStats {
	return models.CacheKindStats{
		Store:       countPriceKind(false),
		Wishlist:    countPriceKind(true),
		Review:      len(loadReviewFile().Items),
		Genre:       len(loadGenreFile().Items),
		FailClass:   countFailClass(),
		Query:       countOwnedQueryFile(),
		Browse:      countBrowseCache(),
		News:        extraCacheOp(&newsFileMu, newsCachePath(), false, false),
		Charts:      extraCacheOp(&chartsFileMu, chartsCachePath(), false, false),
		Humble:      countHumbleCache(),
		Hikari:      countHikariCache(),
		SteamGal:    countSteamGalCache(),
		Dlsite:      countDlsiteCache(),
		BannedGames: countBannedGamesCache(),
	}
}

func (c *Client) ClearCaches(in models.ClearCacheKinds) models.CacheKindStats {
	out := models.CacheKindStats{}
	if in.Store {
		out.Store = c.clearStorePrices()
	}
	if in.Wishlist {
		out.Wishlist = c.clearWishlistPrices()
	}
	if in.Review {
		out.Review = c.clearReviews()
	}
	if in.Genre {
		out.Genre = c.clearGenres()
	}
	if in.FailClass {
		out.FailClass = c.clearFailClass()
	}
	if in.Query {
		out.Query = clearOwnedQueryFile()
	}
	if in.Browse {
		out.Browse = clearBrowseCache()
	}
	if in.News {
		out.News = extraCacheOp(&newsFileMu, newsCachePath(), false, true)
	}
	if in.Charts {
		out.Charts = extraCacheOp(&chartsFileMu, chartsCachePath(), false, true)
	}
	if in.Humble {
		out.Humble = clearHumbleCache()
	}
	if in.Hikari {
		out.Hikari = clearHikariCache()
	}
	if in.SteamGal {
		out.SteamGal = clearSteamGalCache()
	}
	if in.Dlsite {
		out.Dlsite = clearDlsiteCache()
	}
	if in.BannedGames {
		out.BannedGames = clearBannedGamesCache()
	}
	return out
}

type jsonMaps struct {
	Pages map[string]json.RawMessage `json:"pages"`
	Items map[string]json.RawMessage `json:"items"`
}

func countFilePresent(path string) int {
	if _, err := os.Stat(path); err == nil {
		return 1
	}
	return 0
}

func countJSONMaps(path string) int {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	var d jsonMaps
	if json.Unmarshal(raw, &d) != nil {
		return 0
	}
	return len(d.Pages) + len(d.Items)
}

func extraCacheOp(mu *sync.Mutex, path string, maps, clear bool) int {
	if mu != nil {
		mu.Lock()
		defer mu.Unlock()
	}
	n := 0
	if maps {
		n = countJSONMaps(path)
	} else {
		n = countFilePresent(path)
	}
	if clear && countFilePresent(path) > 0 {
		_ = os.Remove(path)
	}
	return n
}

func countHumbleCache() int {
	return extraCacheOp(&humbleListMu, humbleListPath(), false, false) +
		extraCacheOp(&humbleDetailMu, humbleDetailPath(), true, false)
}

func clearHumbleCache() int {
	return extraCacheOp(&humbleListMu, humbleListPath(), false, true) +
		extraCacheOp(&humbleDetailMu, humbleDetailPath(), true, true)
}

func countHikariCache() int {
	return extraCacheOp(&hikariListMu, hikariListPath(), false, false) +
		extraCacheOp(&hikariDetailMu, hikariDetailPath(), true, false)
}

func clearHikariCache() int {
	return extraCacheOp(&hikariListMu, hikariListPath(), false, true) +
		extraCacheOp(&hikariDetailMu, hikariDetailPath(), true, true)
}

func countSteamGalCache() int {
	return extraCacheOp(&steamGalListMu, steamGalListFile(), true, false) +
		extraCacheOp(&steamGalDetailMu, steamGalDetailPath(), true, false)
}

func clearSteamGalCache() int {
	return extraCacheOp(&steamGalListMu, steamGalListFile(), true, true) +
		extraCacheOp(&steamGalDetailMu, steamGalDetailPath(), true, true)
}

func countDlsiteCache() int {
	return extraCacheOp(&dlsiteListMu, dlsiteListFile(), true, false) +
		extraCacheOp(&dlsiteProductMu, dlsiteProductFile(), true, false)
}

func clearDlsiteCache() int {
	return extraCacheOp(&dlsiteListMu, dlsiteListFile(), true, true) +
		extraCacheOp(&dlsiteProductMu, dlsiteProductFile(), true, true)
}

func (c *Client) clearStorePrices() int {
	n := clearPriceKind(false)
	c.dropDetailsKind(false)
	return n
}

func (c *Client) clearWishlistPrices() int {
	n := clearPriceKind(true)
	c.dropDetailsKind(true)
	return n
}

func (c *Client) clearReviews() int {
	n := clearReviewFileAll()
	c.reviewMu.Lock()
	c.reviews = map[string]models.AppReviewItem{}
	c.reviewMu.Unlock()
	return n
}

func (c *Client) clearGenres() int {
	n := clearGenreFileAll()
	c.genreMu.Lock()
	c.genres = map[int]models.AppGenreItem{}
	c.genreMu.Unlock()
	return n
}

func (c *Client) clearFailClass() int {
	n := clearFailClassFile()
	c.stripDetailFailKinds()
	c.stripReviewFailKinds()
	c.stripGenreFailKinds()
	return n
}

func (c *Client) dropDetailsKind(wishlist bool) {
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for k := range c.details {
		if strings.Contains(k, ":WL-") == wishlist {
			delete(c.details, k)
		}
	}
}

func (c *Client) stripDetailFailKinds() {
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for k, it := range c.details {
		it.FailKind = ""
		c.details[k] = it
	}
}

func (c *Client) stripReviewFailKinds() {
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for k, it := range c.reviews {
		it.FailKind = ""
		c.reviews[k] = it
	}
}

func (c *Client) stripGenreFailKinds() {
	c.genreMu.Lock()
	defer c.genreMu.Unlock()
	for k, it := range c.genres {
		it.FailKind = ""
		c.genres[k] = it
	}
}
