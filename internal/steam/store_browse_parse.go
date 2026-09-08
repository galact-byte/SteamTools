package steam

import (
	"encoding/json"
	"html"
	"math"
	"strconv"
	"strings"
	"unicode"

	"SteamTools/internal/models"
)

var browseZeroDec = map[string]struct{}{
	"JPY": {}, "KRW": {}, "VND": {}, "CLP": {}, "ISK": {},
}

func parseBrowseCategory(raw json.RawMessage) []models.StoreBrowseItem {
	if len(raw) == 0 {
		return nil
	}
	var cat struct {
		Items []struct {
			ID              json.RawMessage `json:"id"`
			Name            string          `json:"name"`
			Discounted      bool            `json:"discounted"`
			DiscountPercent int             `json:"discount_percent"`
			OriginalPrice   int             `json:"original_price"`
			FinalPrice      int             `json:"final_price"`
			Currency        string          `json:"currency"`
			LargeCapsule    string          `json:"large_capsule_image"`
			SmallCapsule    string          `json:"small_capsule_image"`
			HeaderImage     string          `json:"header_image"`
		} `json:"items"`
	}
	if json.Unmarshal(raw, &cat) != nil {
		return nil
	}
	out := make([]models.StoreBrowseItem, 0, len(cat.Items))
	for _, it := range cat.Items {
		id := parseFlexibleAppID(it.ID)
		if id <= 0 {
			continue
		}
		out = append(out, models.StoreBrowseItem{
			AppID:           id,
			Name:            strings.TrimSpace(it.Name),
			Capsule:         firstNonEmpty(it.LargeCapsule, it.HeaderImage, it.SmallCapsule, browseCapsuleURL(id)),
			PriceCents:      it.FinalPrice,
			InitialCents:    it.OriginalPrice,
			DiscountPercent: it.DiscountPercent,
			Currency:        it.Currency,
			IsFree:          it.FinalPrice == 0 && it.OriginalPrice > 0 && it.DiscountPercent == 0,
			Price:           browseListPrice(it.FinalPrice, it.OriginalPrice, it.Currency),
			InitialPrice:    formatBrowseCents(it.OriginalPrice, it.Currency, false),
		})
	}
	return out
}

func browseListPrice(final, original int, currency string) string {
	if final == 0 && original == 0 {
		return ""
	}
	if final == 0 {
		return "免费"
	}
	return formatBrowseCents(final, currency, false)
}

func firstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

func browseCapsuleURL(appID int) string {
	return "https://cdn.akamai.steamstatic.com/steam/apps/" + strconv.Itoa(appID) + "/header.jpg"
}

func formatBrowseCents(cents int, currency string, free bool) string {
	if free || cents <= 0 {
		if free {
			return "免费"
		}
		return ""
	}
	n := float64(cents) / 100
	switch strings.ToUpper(currency) {
	case "CNY", "RMB":
		return "¥ " + trimMoney(n)
	case "USD":
		return "$" + trimMoney(n)
	case "EUR":
		return "€ " + trimMoney(n)
	default:
		if currency == "" {
			return trimMoney(n)
		}
		return currency + " " + trimMoney(n)
	}
}

func trimMoney(n float64) string {
	s := strconv.FormatFloat(n, 'f', 2, 64)
	s = strings.TrimRight(s, "0")
	return strings.TrimRight(s, ".")
}

func parseBrowseSearchHTML(raw, currency string) []models.StoreBrowseItem {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := browseAppRe.Split(raw, -1)
	ids := browseAppRe.FindAllStringSubmatch(raw, -1)
	out := make([]models.StoreBrowseItem, 0, len(ids))
	seen := map[int]bool{}
	for i, m := range ids {
		if len(m) < 2 {
			continue
		}
		id, err := strconv.Atoi(m[1])
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		chunk := ""
		if i+1 < len(parts) {
			chunk = parts[i+1]
		}
		out = append(out, fillSearchChunk(id, chunk, currency))
	}
	return out
}

func fillSearchChunk(id int, chunk, currency string) models.StoreBrowseItem {
	item := models.StoreBrowseItem{
		AppID: id, Name: "AppID " + strconv.Itoa(id), Capsule: browseCapsuleURL(id), Currency: currency,
	}
	if tm := browseTitleRe.FindStringSubmatch(chunk); len(tm) > 1 {
		item.Name = strings.TrimSpace(html.UnescapeString(tm[1]))
	}
	if cm := browseCapRe.FindStringSubmatch(chunk); len(cm) > 1 {
		item.Capsule = html.UnescapeString(cm[1])
	}
	if pm := browsePctRe.FindStringSubmatch(chunk); len(pm) > 1 {
		item.DiscountPercent, _ = strconv.Atoi(pm[1])
		if item.DiscountPercent < 0 {
			item.DiscountPercent = -item.DiscountPercent
		}
	}
	if fm := browseFinalRe.FindStringSubmatch(chunk); len(fm) > 1 {
		item.Price = strings.TrimSpace(html.UnescapeString(fm[1]))
	}
	if om := browseOrigRe.FindStringSubmatch(chunk); len(om) > 1 {
		item.InitialPrice = strings.TrimSpace(html.UnescapeString(om[1]))
	}
	low := strings.ToLower(item.Price)
	if item.Price == "" || strings.Contains(low, "free") || item.Price == "免费" {
		if strings.Contains(low, "free") || item.Price == "免费" {
			item.IsFree = true
			item.Price = "免费"
		}
	}
	if !item.IsFree {
		item.PriceCents = parseSteamDisplayCents(item.Price, currency)
		item.InitialCents = parseSteamDisplayCents(item.InitialPrice, currency)
	}
	return item
}

// parseSteamDisplayCents 解析商店列表价：乌区/俄区等用 1 959,00₴，美区用 $19.99。
func parseSteamDisplayCents(text, currency string) int {
	s := strings.TrimSpace(html.UnescapeString(text))
	if s == "" {
		return 0
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '.' || r == ',' || (r >= '0' && r <= '9'):
			b.WriteRune(r)
		case unicode.IsSpace(r):
			// 千分位空格 / NBSP
		}
	}
	s = b.String()
	if s == "" {
		return 0
	}
	lastComma := strings.LastIndexByte(s, ',')
	lastDot := strings.LastIndexByte(s, '.')
	switch {
	case lastComma >= 0 && lastDot >= 0:
		if lastComma > lastDot {
			intPart := strings.ReplaceAll(s[:lastComma], ".", "")
			intPart = strings.ReplaceAll(intPart, ",", "")
			s = intPart + "." + s[lastComma+1:]
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case lastComma >= 0:
		after := s[lastComma+1:]
		if len(after) <= 2 {
			s = strings.ReplaceAll(s[:lastComma], ",", "") + "." + after
		} else {
			s = strings.ReplaceAll(s, ",", "")
		}
	case lastDot >= 0:
		first := strings.IndexByte(s, '.')
		if first != lastDot {
			s = strings.ReplaceAll(s[:lastDot], ".", "") + "." + s[lastDot+1:]
		} else if len(s[lastDot+1:]) == 3 {
			if _, zero := browseZeroDec[strings.ToUpper(strings.TrimSpace(currency))]; !zero {
				s = strings.ReplaceAll(s, ".", "")
			}
		}
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || n <= 0 {
		return 0
	}
	if _, ok := browseZeroDec[strings.ToUpper(strings.TrimSpace(currency))]; ok {
		return int(math.Round(n))
	}
	return int(math.Round(n * 100))
}

func parseBrowseDetailBody(body []byte, appID int) (models.StoreBrowseDetailResult, bool) {
	var parsed map[string]json.RawMessage
	if json.Unmarshal(body, &parsed) != nil {
		return models.StoreBrowseDetailResult{}, false
	}
	raw, ok := parsed[strconv.Itoa(appID)]
	if !ok {
		return models.StoreBrowseDetailResult{}, false
	}
	var entry struct {
		Success bool `json:"success"`
		Data    struct {
			Name             string `json:"name"`
			HeaderImage      string `json:"header_image"`
			ShortDescription string `json:"short_description"`
			IsFree           bool   `json:"is_free"`
			DLC              []int  `json:"dlc"`
			PriceOverview    *struct {
				FinalFormatted string `json:"final_formatted"`
			} `json:"price_overview"`
			Screenshots []struct {
				PathThumbnail string `json:"path_thumbnail"`
			} `json:"screenshots"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &entry) != nil || !entry.Success {
		return models.StoreBrowseDetailResult{}, false
	}
	shots := make([]string, 0, 8)
	for _, s := range entry.Data.Screenshots {
		if s.PathThumbnail != "" {
			shots = append(shots, s.PathThumbnail)
		}
		if len(shots) >= 8 {
			break
		}
	}
	price := "免费"
	if !entry.Data.IsFree && entry.Data.PriceOverview != nil {
		price = entry.Data.PriceOverview.FinalFormatted
	}
	return models.StoreBrowseDetailResult{
		AppID:       appID,
		Name:        entry.Data.Name,
		HeaderImage: entry.Data.HeaderImage,
		Summary:     strings.TrimSpace(entry.Data.ShortDescription),
		Screenshots: shots,
		Dlc:         entry.Data.DLC,
		Price:       price,
		StoreURL:    "https://store.steampowered.com/app/" + strconv.Itoa(appID),
	}, true
}
