package fx

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/httpx"
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	apiBase  = "https://open.er-api.com/v6/latest/"
	cacheTTL = 12 * time.Hour
)

type CachedRate struct {
	Rate float64 `json:"rate"`
	At   string  `json:"at"`
}

type fileData struct {
	Version int                    `json:"version"`
	Rates   map[string]CachedRate  `json:"rates"`
	Manual  map[string]float64     `json:"manual"`
}

var mu sync.Mutex

func filePath() string {
	return filepath.Join(settings.ConfigDir(), "fx.json")
}

func loadFile() fileData {
	raw, err := os.ReadFile(filePath())
	if err != nil {
		return emptyFile()
	}
	var probe map[string]json.RawMessage
	if json.Unmarshal(raw, &probe) != nil {
		return emptyFile()
	}
	d := emptyFile()
	if m, ok := probe["manual"]; ok {
		_ = json.Unmarshal(m, &d.Manual)
	}
	if d.Manual == nil {
		d.Manual = map[string]float64{}
	}
	ratesRaw, ok := probe["rates"]
	if !ok {
		return d
	}
	var v2 map[string]CachedRate
	if json.Unmarshal(ratesRaw, &v2) == nil && isV2Rates(v2) {
		d.Rates = v2
		return d
	}
	var v1 map[string]float64
	if json.Unmarshal(ratesRaw, &v1) != nil {
		return d
	}
	at := ""
	if fa, ok := probe["fetchedAt"]; ok {
		_ = json.Unmarshal(fa, &at)
	}
	for k, v := range v1 {
		cur := NormalizeCurrency(k)
		if cur != "" && v > 0 {
			d.Rates[cur] = CachedRate{Rate: v, At: at}
		}
	}
	return d
}

func emptyFile() fileData {
	return fileData{Version: 2, Rates: map[string]CachedRate{}, Manual: map[string]float64{}}
}

func isV2Rates(m map[string]CachedRate) bool {
	if len(m) == 0 {
		return true
	}
	for _, v := range m {
		if v.Rate > 0 || v.At != "" {
			return true
		}
	}
	return false
}

func saveFile(d fileData) error {
	d.Version = 2
	if d.Rates == nil {
		d.Rates = map[string]CachedRate{}
	}
	if d.Manual == nil {
		d.Manual = map[string]float64{}
	}
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filePath(), raw, 0o600)
}

func mergeRates(d fileData) map[string]float64 {
	out := map[string]float64{"CNY": 1}
	for k, v := range d.Rates {
		if v.Rate > 0 {
			out[strings.ToUpper(k)] = v.Rate
		}
	}
	for k, v := range d.Manual {
		if v > 0 {
			out[strings.ToUpper(k)] = v
		}
	}
	return out
}

func GetRates(regions, currencies []string) models.ExchangeRatesDTO {
	return syncRates(regions, currencies, false)
}

func RefreshRates(regions, currencies []string) models.ExchangeRatesDTO {
	return syncRates(regions, currencies, true)
}

func SaveManual(manual map[string]float64) models.ExchangeRatesDTO {
	mu.Lock()
	defer mu.Unlock()
	d := loadFile()
	d.Manual = normalizeManual(manual)
	_ = saveFile(d)
	return toDTO(d, nil, nil, sourceOf(d, "manual"), "")
}

func syncRates(regions, currencies []string, force bool) models.ExchangeRatesDTO {
	mu.Lock()
	defer mu.Unlock()
	d := loadFile()
	needed := normalizeNeeded(currencies)
	regions = normalizeRegions(regions)
	failed := make([]string, 0)
	fetchedAny := false

	if _, ok := d.Rates["CNY"]; !ok {
		d.Rates["CNY"] = CachedRate{Rate: 1, At: time.Now().UTC().Format(time.RFC3339)}
	}

	for _, cur := range needed {
		if cur == "CNY" {
			continue
		}
		if !force && hasFresh(d, cur) {
			continue
		}
		rate, err := fetchOne(cur)
		if err != nil {
			failed = append(failed, cur)
			continue
		}
		d.Rates[cur] = CachedRate{Rate: rate, At: time.Now().UTC().Format(time.RFC3339)}
		fetchedAny = true
	}
	_ = saveFile(d)

	src := sourceOf(d, "cache")
	if fetchedAny {
		src = "api"
	}
	warn := ""
	merged := mergeRates(d)
	missing := missingCurrencies(needed, merged)
	if len(failed) > 0 && len(missing) > 0 {
		warn = "汇率获取失败，请手动填写汇率"
	} else if len(failed) > 0 {
		warn = "部分汇率刷新失败，已使用本地缓存"
	}
	return toDTO(d, regions, failed, src, warn)
}

func normalizeNeeded(currencies []string) []string {
	seen := map[string]bool{"CNY": true}
	out := []string{"CNY"}
	for _, c := range currencies {
		c = NormalizeCurrency(c)
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

func normalizeRegions(regions []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(regions))
	for _, r := range regions {
		r = settings.NormalizeRegion(r)
		if seen[r] {
			continue
		}
		seen[r] = true
		out = append(out, r)
	}
	if len(out) == 0 {
		return []string{"CN"}
	}
	sort.Strings(out)
	return out
}

func hasFresh(d fileData, cur string) bool {
	item, ok := d.Rates[cur]
	if !ok || item.Rate <= 0 {
		return false
	}
	t, err := time.Parse(time.RFC3339, item.At)
	if err != nil {
		return false
	}
	return time.Since(t) < cacheTTL
}

func missingCurrencies(needed []string, merged map[string]float64) []string {
	var out []string
	for _, c := range needed {
		if c == "CNY" {
			continue
		}
		if merged[c] <= 0 {
			out = append(out, c)
		}
	}
	return out
}

func fetchOne(currency string) (float64, error) {
	req, err := http.NewRequest(http.MethodGet, apiBase+currency, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "SteamTools/1.0")
	resp, err := httpx.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Result string             `json:"result"`
		Rates  map[string]float64 `json:"rates"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0, err
	}
	if parsed.Result != "success" || len(parsed.Rates) == 0 {
		return 0, fmt.Errorf("汇率响应无效")
	}
	cny, ok := parsed.Rates["CNY"]
	if !ok || cny <= 0 {
		return 0, fmt.Errorf("无 CNY 汇率")
	}
	return cny, nil
}

func normalizeManual(in map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for k, v := range in {
		k = NormalizeCurrency(k)
		if k != "" && v > 0 {
			out[k] = v
		}
	}
	return out
}

func sourceOf(d fileData, fallback string) string {
	if len(d.Manual) > 0 && len(d.Rates) <= 1 {
		return "manual"
	}
	if fallback != "" {
		return fallback
	}
	if len(d.Rates) > 0 {
		return "cache"
	}
	return "manual"
}

func latestUpdatedAt(d fileData) string {
	latest := ""
	for _, v := range d.Rates {
		if v.At > latest {
			latest = v.At
		}
	}
	return latest
}

func toDTO(d fileData, requested, failed []string, source, warning string) models.ExchangeRatesDTO {
	return models.ExchangeRatesDTO{
		Rates:     mergeRates(d),
		Manual:    d.Manual,
		UpdatedAt: latestUpdatedAt(d),
		Source:    source,
		Warning:   warning,
		Requested: requested,
		Failed:    failed,
	}
}
