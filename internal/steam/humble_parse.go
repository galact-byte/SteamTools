package steam

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

var (
	errHumbleEmpty = fmt.Errorf("empty")
	humbleTagRe    = regexp.MustCompile(`(?s)<[^>]+>`)
)

type hbMoney struct {
	Currency string  `json:"currency"`
	Amount   float64 `json:"amount"`
}

type hbProduct struct {
	MachineName string   `json:"machine_name"`
	TileName    string   `json:"tile_name"`
	ProductURL  string   `json:"product_url"`
	TileImage   string   `json:"tile_image"`
	Marketing   string   `json:"marketing_blurb"`
	ShortBlurb  string   `json:"short_marketing_blurb"`
	Highlights  []string `json:"highlights"`
	HoverHigh   []string `json:"hover_highlights"`
	Start       string   `json:"start_date|datetime"`
	End         string   `json:"end_date|datetime"`
	Sold        float64  `json:"bundles_sold|decimal"`
}

func extractScriptJSON(body []byte, id string) ([]byte, error) {
	html := string(body)
	i := strings.Index(html, `id="`+id+`"`)
	if i < 0 {
		return nil, fmt.Errorf("parse")
	}
	gt := strings.Index(html[i:], ">")
	endRel := strings.Index(html[i:], "</script>")
	if gt < 0 || endRel < 0 || gt >= endRel {
		return nil, fmt.Errorf("parse")
	}
	raw := strings.TrimSpace(html[i+gt+1 : i+endRel])
	if !json.Valid([]byte(raw)) {
		return nil, fmt.Errorf("parse")
	}
	return []byte(raw), nil
}

func parseHumbleLanding(raw []byte) []models.HumbleBundleItem {
	var root struct {
		Data struct {
			Games struct {
				Mosaic []struct {
					Products []hbProduct `json:"products"`
				} `json:"mosaic"`
			} `json:"games"`
		} `json:"data"`
	}
	if json.Unmarshal(raw, &root) != nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]models.HumbleBundleItem, 0)
	for _, mos := range root.Data.Games.Mosaic {
		for _, p := range mos.Products {
			item, ok := humbleProductItem(p)
			if !ok || seen[item.MachineName] {
				continue
			}
			seen[item.MachineName] = true
			out = append(out, item)
		}
	}
	return out
}

func humbleProductItem(p hbProduct) (models.HumbleBundleItem, bool) {
	path := strings.TrimSpace(p.ProductURL)
	if !isHumbleGamesPath(path) || strings.TrimSpace(p.TileName) == "" {
		return models.HumbleBundleItem{}, false
	}
	name := strings.TrimSpace(p.MachineName)
	if name == "" {
		name = path
	}
	return models.HumbleBundleItem{
		MachineName: name,
		Name:        strings.TrimSpace(p.TileName),
		URL:         humbleBaseURL + path,
		Path:        path,
		Image:       strings.TrimSpace(p.TileImage),
		Blurb:       firstNonEmpty(stripHumbleHTML(p.ShortBlurb), stripHumbleHTML(p.Marketing)),
		Highlights:  humbleHighlights(p),
		StartAt:     strings.TrimSpace(p.Start),
		EndAt:       strings.TrimSpace(p.End),
		Sold:        int(p.Sold),
	}, true
}

func isHumbleGamesPath(p string) bool {
	p = strings.TrimSpace(p)
	if !strings.HasPrefix(p, "/games/") || strings.Contains(p, "..") || strings.Contains(p, "://") {
		return false
	}
	return len(p) > len("/games/")
}

func humbleHighlights(p hbProduct) []string {
	if len(p.Highlights) > 0 {
		return p.Highlights
	}
	return p.HoverHigh
}

func stripHumbleHTML(s string) string {
	s = humbleTagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

func formatHBMoney(m hbMoney) string {
	if m.Currency == "" && m.Amount == 0 {
		return ""
	}
	n := strconv.FormatFloat(m.Amount, 'f', 2, 64)
	switch strings.ToUpper(m.Currency) {
	case "CNY", "RMB":
		return "¥" + n
	case "USD":
		return "$" + n
	case "EUR":
		return "€" + n
	default:
		return strings.TrimSpace(n + " " + m.Currency)
	}
}
