package steam

import (
	"strings"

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
		Store:     countPriceKind(false),
		Wishlist:  countPriceKind(true),
		Review:    len(loadReviewFile().Items),
		Genre:     len(loadGenreFile().Items),
		FailClass: countFailClass(),
		Query:     countOwnedQueryFile(),
		Browse:    countBrowseCache(),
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
	return out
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
