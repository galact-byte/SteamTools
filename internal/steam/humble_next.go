package steam

import (
	"bytes"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"SteamTools/internal/models"
)

// Humble 的 Next.js 页面将同一条记录拆在多个脚本中。仅读取文本分片，
// 合并后解码目标字段；其余记录可能是引用或带长度前缀的非 JSON 文本。
func humbleNextField(body []byte, field string, out any) bool {
	var stream bytes.Buffer
	for {
		_, tail, found := bytes.Cut(body, []byte("self.__next_f.push([1,"))
		if !found {
			break
		}
		script, rest, closed := bytes.Cut(tail, []byte("</script>"))
		encoded, complete := bytes.CutSuffix(bytes.TrimSpace(script), []byte("])"))
		var chunk string
		if !closed || !complete || json.Unmarshal(encoded, &chunk) != nil {
			return false
		}
		stream.WriteString(chunk)
		body = rest
	}
	marker := []byte(`"` + field + `":`)
	data := stream.Bytes()
	for {
		_, value, found := bytes.Cut(data, marker)
		if !found {
			return false
		}
		value = bytes.TrimSpace(value)
		if len(value) > 0 && (value[0] == '[' || value[0] == '{') {
			return json.NewDecoder(bytes.NewReader(value)).Decode(out) == nil
		}
		data = value
	}
}

func parseHumbleListPage(body []byte) []models.HumbleBundleItem {
	if raw, err := extractScriptJSON(body, "landingPage-json-data"); err == nil {
		return parseHumbleLanding(raw)
	}
	var feed []struct{ Value json.RawMessage }
	if !humbleNextField(body, "feedItems", &feed) {
		return nil
	}
	var items []models.HumbleBundleItem
	seen := map[string]bool{}
	for _, entry := range feed {
		var p struct {
			Category, ProductType, ProductKey string
			URL, Title, Thumbnail, EndDate    string
			IncludedItemTitles                []string
			NumSold                           float64
		}
		if json.Unmarshal(entry.Value, &p) != nil || p.Category != "games" || p.ProductType != "humble-bundle" {
			continue
		}
		item, ok := humbleProductItem(hbProduct{
			MachineName: p.ProductKey, ProductURL: p.URL, TileName: p.Title,
			TileImage: p.Thumbnail, Highlights: p.IncludedItemTitles, End: p.EndDate, Sold: p.NumSold,
		})
		if ok && !seen[item.MachineName] {
			seen[item.MachineName] = true
			items = append(items, item)
		}
	}
	return items
}

type hbPageMoney struct {
	Amount       *float64
	CurrencyCode string
}

func (m hbPageMoney) text() string {
	if m.Amount == nil || m.CurrencyCode == "" || *m.Amount < 0 {
		return ""
	}
	return formatHBMoney(hbMoney{Currency: m.CurrencyCode, Amount: *m.Amount})
}

type hbPageTier struct {
	ID          string
	Price       hbPageMoney
	BundleItems []json.RawMessage
}

var humbleItemRef = regexp.MustCompile(`^\$[0-9a-f]+:.*:bundlePage:tiers:([0-9]+):bundleItems:([0-9]+)$`)

func humblePageGame(raw json.RawMessage, tiers []hbPageTier) (models.HumbleBundleGame, bool) {
	if len(raw) > 0 && raw[0] == '"' {
		var ref string
		if json.Unmarshal(raw, &ref) != nil {
			return models.HumbleBundleGame{}, false
		}
		parts := humbleItemRef.FindStringSubmatch(ref)
		if parts == nil {
			return models.HumbleBundleGame{}, false
		}
		i, errI := strconv.Atoi(parts[1])
		j, errJ := strconv.Atoi(parts[2])
		if errI != nil || errJ != nil || i >= len(tiers) || j >= len(tiers[i].BundleItems) {
			return models.HumbleBundleGame{}, false
		}
		raw = tiers[i].BundleItems[j]
	}
	var item struct{ Key, Title string }
	if json.Unmarshal(raw, &item) != nil || strings.TrimSpace(item.Key) == "" || strings.TrimSpace(item.Title) == "" {
		return models.HumbleBundleGame{}, false
	}
	return models.HumbleBundleGame{MachineName: item.Key, Name: item.Title}, true
}

func parseHumbleDetailPage(body []byte, path string) (models.HumbleBundleDetailResult, bool) {
	if raw, err := extractScriptJSON(body, "webpack-bundle-page-data"); err == nil {
		return parseHumbleDetail(raw, path)
	}
	var page struct {
		Slug, Title, BundleType, EndDate string
		Value                            hbPageMoney
		Tiers                            []hbPageTier
	}
	if !humbleNextField(body, "bundlePage", &page) || page.BundleType != "games" ||
		"/games/"+page.Slug != path || strings.TrimSpace(page.Title) == "" || len(page.Tiers) == 0 {
		return models.HumbleBundleDetailResult{}, false
	}
	// 引用的下标按官网原始顺序计算，不能原地按价格重排。
	ordered := append([]hbPageTier(nil), page.Tiers...)
	for _, tier := range ordered {
		if tier.ID == "" || tier.Price.text() == "" || len(tier.BundleItems) == 0 {
			return models.HumbleBundleDetailResult{}, false
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool { return *ordered[i].Price.Amount < *ordered[j].Price.Amount })
	out := models.HumbleBundleDetailResult{
		MachineName: page.Slug, Name: page.Title, Path: path, URL: humbleBaseURL + path,
		EndAt: page.EndDate, MSRP: page.Value.text(), MinPrice: ordered[0].Price.text(),
		CachedAt: time.Now().UTC().Format(time.RFC3339),
	}
	seen := map[string]bool{}
	for _, tier := range ordered {
		t := models.HumbleBundleTier{ID: tier.ID, Price: tier.Price.text(), Currency: tier.Price.CurrencyCode}
		for _, raw := range tier.BundleItems {
			game, ok := humblePageGame(raw, page.Tiers)
			if !ok {
				return models.HumbleBundleDetailResult{}, false
			}
			if !seen[game.MachineName] {
				seen[game.MachineName] = true
				t.Items = append(t.Items, game)
			}
		}
		out.Tiers = append(out.Tiers, t)
	}
	return out, true
}
