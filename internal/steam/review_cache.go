package steam

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const reviewCacheTTL = 12 * time.Hour

type reviewFile struct {
	Version int                        `json:"version"`
	Items   map[string]cachedReviewRec `json:"items"`
}

type cachedReviewRec struct {
	AppID           int    `json:"appId"`
	CC              string `json:"cc"`
	TotalReviews    int    `json:"totalReviews"`
	TotalPositive   int    `json:"totalPositive"`
	TotalNegative   int    `json:"totalNegative"`
	PositivePercent string `json:"positivePercent"`
	ReviewScore     string `json:"reviewScore"`
	At              string `json:"at"`
}

var reviewFileMu sync.Mutex

func reviewCachePath() string {
	return filepath.Join(settings.ConfigDir(), "store_reviews.json")
}

func emptyReviewFile() reviewFile {
	return reviewFile{Version: 1, Items: map[string]cachedReviewRec{}}
}

func loadReviewFile() reviewFile {
	reviewFileMu.Lock()
	defer reviewFileMu.Unlock()
	return loadReviewFileLocked()
}

func loadReviewFileLocked() reviewFile {
	raw, err := os.ReadFile(reviewCachePath())
	if err != nil {
		return emptyReviewFile()
	}
	var d reviewFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return emptyReviewFile()
	}
	d.Version = 1
	return d
}

func saveReviewFileLocked(d reviewFile) {
	d.Version = 1
	if d.Items == nil {
		d.Items = map[string]cachedReviewRec{}
	}
	now := time.Now()
	for k, rec := range d.Items {
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > reviewCacheTTL {
			delete(d.Items, k)
		}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(reviewCachePath(), raw, 0o600)
}

func recToReview(rec cachedReviewRec) models.AppReviewItem {
	return models.AppReviewItem{
		AppID:           rec.AppID,
		TotalReviews:    rec.TotalReviews,
		TotalPositive:   rec.TotalPositive,
		TotalNegative:   rec.TotalNegative,
		PositivePercent: rec.PositivePercent,
		ReviewScore:     rec.ReviewScore,
		CachedAt:        rec.At,
	}
}

func reviewToRec(item models.AppReviewItem, cc string) cachedReviewRec {
	at := item.CachedAt
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
	}
	return cachedReviewRec{
		AppID:           item.AppID,
		CC:              cc,
		TotalReviews:    item.TotalReviews,
		TotalPositive:   item.TotalPositive,
		TotalNegative:   item.TotalNegative,
		PositivePercent: item.PositivePercent,
		ReviewScore:     item.ReviewScore,
		At:              at,
	}
}

func dropReviewFileKey(appID int, cc string) {
	reviewFileMu.Lock()
	defer reviewFileMu.Unlock()
	d := loadReviewFileLocked()
	if d.Items == nil {
		return
	}
	delete(d.Items, detailKey(appID, cc))
	saveReviewFileLocked(d)
}

func (c *Client) hydrateReviewCache(appIDs []int, cc string) {
	file := loadReviewFile()
	now := time.Now()
	c.reviewMu.Lock()
	defer c.reviewMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		if item, ok := c.reviews[key]; ok && !item.ReviewFailed && !item.Pending {
			continue
		}
		rec, ok := file.Items[key]
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > reviewCacheTTL {
			continue
		}
		c.reviews[key] = recToReview(rec)
	}
}

func persistReviewItems(items []models.AppReviewItem, cc string) {
	if len(items) == 0 {
		return
	}
	reviewFileMu.Lock()
	defer reviewFileMu.Unlock()
	d := loadReviewFileLocked()
	if d.Items == nil {
		d.Items = map[string]cachedReviewRec{}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		if item.ReviewFailed || item.Pending {
			continue
		}
		if item.CachedAt == "" {
			item.CachedAt = now
		}
		d.Items[detailKey(item.AppID, cc)] = reviewToRec(item, cc)
	}
	saveReviewFileLocked(d)
}
