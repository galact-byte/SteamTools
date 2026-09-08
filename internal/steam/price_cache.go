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

const priceCacheTTL = 12 * time.Hour

type priceFile struct {
	Version int                       `json:"version"`
	Items   map[string]cachedPriceRec `json:"items"`
}

type cachedPriceRec struct {
	AppID           int    `json:"appId"`
	CC              string `json:"cc"`
	Name            string `json:"name"`
	HeaderImage     string `json:"headerImage"`
	Price           string `json:"price"`
	PriceCents      int    `json:"priceCents"`
	Currency        string `json:"currency"`
	InitialPrice    string `json:"initialPrice"`
	InitialCents    int    `json:"initialCents"`
	DiscountPercent int    `json:"discountPercent"`
	IsDiscounted    bool   `json:"isDiscounted"`
	IsFree          bool   `json:"isFree"`
	Unsupported     bool   `json:"unsupported"`
	FailReason      string `json:"failReason"`
	At              string `json:"at"`
}

var priceFileMu sync.Mutex

func priceCachePath() string {
	return filepath.Join(settings.ConfigDir(), "store_prices.json")
}

func emptyPriceFile() priceFile {
	return priceFile{Version: 1, Items: map[string]cachedPriceRec{}}
}

func loadPriceFile() priceFile {
	priceFileMu.Lock()
	defer priceFileMu.Unlock()
	return loadPriceFileLocked()
}

func loadPriceFileLocked() priceFile {
	raw, err := os.ReadFile(priceCachePath())
	if err != nil {
		return emptyPriceFile()
	}
	var d priceFile
	if json.Unmarshal(raw, &d) != nil || d.Items == nil {
		return emptyPriceFile()
	}
	d.Version = 1
	return d
}

func savePriceFileLocked(d priceFile) {
	d.Version = 1
	if d.Items == nil {
		d.Items = map[string]cachedPriceRec{}
	}
	now := time.Now()
	for k, rec := range d.Items {
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > priceCacheTTL {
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
	_ = os.WriteFile(priceCachePath(), raw, 0o600)
}

func recToItem(rec cachedPriceRec) models.AppDetailItem {
	return models.AppDetailItem{
		AppID:           rec.AppID,
		Name:            rec.Name,
		HeaderImage:     rec.HeaderImage,
		Price:           rec.Price,
		PriceCents:      rec.PriceCents,
		Currency:        rec.Currency,
		InitialPrice:    rec.InitialPrice,
		InitialCents:    rec.InitialCents,
		DiscountPercent: rec.DiscountPercent,
		IsDiscounted:    rec.IsDiscounted,
		IsFree:          rec.IsFree,
		Unsupported:     rec.Unsupported,
		FailReason:      rec.FailReason,
		CachedAt:        rec.At,
	}
}

func itemToRec(item models.AppDetailItem, cc string) cachedPriceRec {
	at := item.CachedAt
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
	}
	return cachedPriceRec{
		AppID:           item.AppID,
		CC:              cc,
		Name:            item.Name,
		HeaderImage:     item.HeaderImage,
		Price:           item.Price,
		PriceCents:      item.PriceCents,
		Currency:        item.Currency,
		InitialPrice:    item.InitialPrice,
		InitialCents:    item.InitialCents,
		DiscountPercent: item.DiscountPercent,
		IsDiscounted:    item.IsDiscounted,
		IsFree:          item.IsFree,
		Unsupported:     item.Unsupported,
		FailReason:      item.FailReason,
		At:              at,
	}
}

func dropPriceFileKey(appID int, cc string) {
	priceFileMu.Lock()
	defer priceFileMu.Unlock()
	d := loadPriceFileLocked()
	if d.Items == nil {
		return
	}
	delete(d.Items, detailKey(appID, cc))
	savePriceFileLocked(d)
}

func (c *Client) hydratePriceCache(appIDs []int, cc string) {
	file := loadPriceFile()
	now := time.Now()
	c.detailMu.Lock()
	defer c.detailMu.Unlock()
	for _, id := range appIDs {
		key := detailKey(id, cc)
		if item, ok := c.details[key]; ok && !item.PriceFailed && !item.Pending {
			continue
		}
		rec, ok := file.Items[key]
		if !ok {
			continue
		}
		at, err := time.Parse(time.RFC3339, rec.At)
		if err != nil || now.Sub(at) > priceCacheTTL {
			continue
		}
		c.details[key] = recToItem(rec)
	}
}

func persistPriceItems(items []models.AppDetailItem, cc string) {
	if len(items) == 0 {
		return
	}
	priceFileMu.Lock()
	defer priceFileMu.Unlock()
	d := loadPriceFileLocked()
	if d.Items == nil {
		d.Items = map[string]cachedPriceRec{}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		if item.PriceFailed || item.Pending {
			continue
		}
		if item.CachedAt == "" {
			item.CachedAt = now
		}
		d.Items[detailKey(item.AppID, cc)] = itemToRec(item, cc)
	}
	savePriceFileLocked(d)
	persistAppNames(items)
}
