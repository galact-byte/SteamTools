package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	mostPlayedURL    = "https://api.steampowered.com/ISteamChartsService/GetMostPlayedGames/v1/"
	featuredURL      = "https://store.steampowered.com/api/featuredcategories"
	storeSearchURL   = "https://store.steampowered.com/search/results/"
	chartsCacheTTL   = 15 * time.Minute
	playerFetchWorkers = 8
	playerFetchGap     = 50 * time.Millisecond
	maxMostPlayed      = 100
	maxFeaturedItems   = 50
	maxTopRatedItems   = 50
)

var (
	chartsFileMu  sync.Mutex
	searchAppIDRe = regexp.MustCompile(`data-ds-appid="(\d+)"`)
	searchTitleRe = regexp.MustCompile(`(?s)data-ds-appid="(\d+)"[\s\S]*?<span class="title">([^<]+)</span>`)
)

type chartsCacheFile struct {
	Version int                      `json:"version"`
	At      string                   `json:"at"`
	Result  models.SteamChartsResult `json:"result"`
}

func chartsCachePath() string {
	return filepath.Join(settings.ConfigDir(), "steam_charts.json")
}

func chartsFail() error {
	return ErrChartsUnavailable
}

func (c *Client) PeekSteamCharts() models.SteamChartsResult {
	cached, at, ok := loadChartsCacheAny()
	if !ok {
		return models.SteamChartsResult{}
	}
	cached.FromCache = true
	cached.CacheExpired = time.Since(at) > chartsCacheTTL
	cached.CachedAt = at.UTC().Format(time.RFC3339)
	return cached
}

func (c *Client) GetSteamCharts() (models.SteamChartsResult, error) {
	result, err := c.fetchSteamCharts()
	if err != nil {
		return models.SteamChartsResult{}, chartsFail()
	}
	result.FromCache = false
	result.CacheExpired = false
	saveChartsCache(result)
	return result, nil
}

func (c *Client) fetchSteamCharts() (models.SteamChartsResult, error) {
	var (
		mostPlayed models.SteamChartBoard
		peaks      map[int]int
		mpErr      error
		featured   map[string]models.SteamChartBoard
		featErr    error
		topRated   models.SteamChartBoard
		trErr      error
		wg         sync.WaitGroup
	)
	wg.Add(3)
	go func() {
		defer wg.Done()
		mostPlayed, peaks, mpErr = c.fetchMostPlayedBoard()
	}()
	go func() {
		defer wg.Done()
		featured, featErr = c.fetchFeaturedBoards()
	}()
	go func() {
		defer wg.Done()
		topRated, trErr = c.fetchTopRatedBoard()
	}()
	wg.Wait()
	if peaks == nil {
		peaks = map[int]int{}
	}

	boards := make([]models.SteamChartBoard, 0, 5)
	if b, ok := featured["topsellers"]; ok {
		boards = append(boards, b)
	} else {
		boards = append(boards, models.SteamChartBoard{ID: "topsellers", Title: "热销榜"})
	}
	if b, ok := featured["newreleases"]; ok {
		boards = append(boards, b)
	} else {
		boards = append(boards, models.SteamChartBoard{ID: "newreleases", Title: "热销新品"})
	}
	if len(mostPlayed.Items) > 0 {
		boards = append(boards, mostPlayed)
	} else {
		boards = append(boards, models.SteamChartBoard{ID: "mostplayed", Title: "热门游玩"})
	}
	if b, ok := featured["upcoming"]; ok {
		boards = append(boards, b)
	} else {
		boards = append(boards, models.SteamChartBoard{ID: "upcoming", Title: "即将发售"})
	}
	if len(topRated.Items) > 0 {
		boards = append(boards, topRated)
	} else {
		boards = append(boards, models.SteamChartBoard{ID: "toprated", Title: "高评价榜单"})
	}

	total := 0
	for _, b := range boards {
		total += len(b.Items)
	}
	if total == 0 {
		return models.SteamChartsResult{}, chartsFail()
	}

	c.enrichChartBoards(boards, peaks)

	warns := make([]string, 0, 3)
	if mpErr != nil {
		warns = append(warns, "热门游玩")
	}
	if featErr != nil {
		warns = append(warns, "热销/新品/即将发售")
	}
	if trErr != nil {
		warns = append(warns, "高评价")
	}
	result := models.SteamChartsResult{
		Boards:   boards,
		CachedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if len(warns) > 0 {
		result.Warning = "部分榜单获取失败：" + strings.Join(warns, "、") + "。已展示可用数据。"
	}
	return result, nil
}

func (c *Client) fetchMostPlayedBoard() (models.SteamChartBoard, map[int]int, error) {
	board := models.SteamChartBoard{ID: "mostplayed", Title: "热门游玩"}
	peaks := map[int]int{}
	body, status, err := c.getJSON(mostPlayedURL, nil)
	if err != nil && status == 0 {
		return board, peaks, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return board, peaks, err
	}
	var parsed struct {
		Response struct {
			Ranks []struct {
				Rank       int `json:"rank"`
				AppID      int `json:"appid"`
				PeakInGame int `json:"peak_in_game"`
			} `json:"ranks"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return board, peaks, err
	}
	items := make([]models.SteamChartItem, 0, len(parsed.Response.Ranks))
	for i, r := range parsed.Response.Ranks {
		if r.AppID <= 0 {
			continue
		}
		if i >= maxMostPlayed {
			break
		}
		peaks[r.AppID] = r.PeakInGame
		items = append(items, models.SteamChartItem{
			Rank:        r.Rank,
			AppID:       r.AppID,
			PeakPlayers: r.PeakInGame,
			HasPeak:     r.PeakInGame > 0,
		})
	}
	board.Items = items
	if len(items) == 0 {
		return board, peaks, fmt.Errorf("empty")
	}
	return board, peaks, nil
}

func (c *Client) fetchFeaturedBoards() (map[string]models.SteamChartBoard, error) {
	params := url.Values{}
	params.Set("l", "schinese")
	params.Set("cc", "CN")
	body, status, err := c.getJSONWithUA(featuredURL, params, storeBrowserUA, true)
	if err != nil && status == 0 {
		return nil, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, err
	}
	var parsed map[string]json.RawMessage
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	out := map[string]models.SteamChartBoard{}
	type spec struct {
		key   string
		id    string
		title string
	}
	for _, s := range []spec{
		{key: "top_sellers", id: "topsellers", title: "热销榜"},
		{key: "new_releases", id: "newreleases", title: "热销新品"},
		{key: "coming_soon", id: "upcoming", title: "即将发售"},
	} {
		items := parseFeaturedCategory(parsed[s.key], maxFeaturedItems)
		out[s.id] = models.SteamChartBoard{ID: s.id, Title: s.title, Items: items}
	}
	if len(out["topsellers"].Items)+len(out["newreleases"].Items)+len(out["upcoming"].Items) == 0 {
		return out, fmt.Errorf("empty")
	}
	return out, nil
}

func parseFeaturedCategory(raw json.RawMessage, limit int) []models.SteamChartItem {
	if len(raw) == 0 {
		return nil
	}
	var cat struct {
		Items []struct {
			ID   json.RawMessage `json:"id"`
			Name string          `json:"name"`
			Type int             `json:"type"`
		} `json:"items"`
	}
	if json.Unmarshal(raw, &cat) != nil {
		return nil
	}
	out := make([]models.SteamChartItem, 0, len(cat.Items))
	for _, it := range cat.Items {
		appID := parseFlexibleAppID(it.ID)
		if appID <= 0 {
			continue
		}
		name := strings.TrimSpace(it.Name)
		out = append(out, models.SteamChartItem{
			Rank:  len(out) + 1,
			AppID: appID,
			Name:  name,
		})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func parseFlexibleAppID(raw json.RawMessage) int {
	if len(raw) == 0 {
		return 0
	}
	var n int
	if json.Unmarshal(raw, &n) == nil && n > 0 {
		return n
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil && f > 0 {
		return int(f)
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		v, err := strconv.Atoi(strings.TrimSpace(s))
		if err == nil && v > 0 {
			return v
		}
	}
	return 0
}

func (c *Client) fetchTopRatedBoard() (models.SteamChartBoard, error) {
	board := models.SteamChartBoard{ID: "toprated", Title: "高评价榜单"}
	params := url.Values{}
	params.Set("query", "")
	params.Set("start", "0")
	params.Set("count", strconv.Itoa(maxTopRatedItems))
	params.Set("sort_by", "Reviews_DESC")
	params.Set("category1", "998")
	params.Set("infinite", "1")
	params.Set("l", "schinese")
	params.Set("cc", "CN")
	params.Set("ndl", "1")
	body, status, err := c.getJSONWithUA(storeSearchURL, params, storeBrowserUA, true)
	if err != nil && status == 0 {
		return board, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return board, err
	}
	var parsed struct {
		Success     int    `json:"success"`
		ResultsHTML string `json:"results_html"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return board, err
	}
	items := parseSearchHTML(parsed.ResultsHTML, maxTopRatedItems)
	board.Items = items
	if len(items) == 0 {
		return board, fmt.Errorf("empty")
	}
	return board, nil
}

func parseSearchHTML(raw string, limit int) []models.SteamChartItem {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	seen := map[int]bool{}
	out := make([]models.SteamChartItem, 0, limit)
	matches := searchTitleRe.FindAllStringSubmatch(raw, -1)
	for _, m := range matches {
		if len(m) < 3 {
			continue
		}
		id, err := strconv.Atoi(m[1])
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(html.UnescapeString(m[2]))
		out = append(out, models.SteamChartItem{
			Rank:  len(out) + 1,
			AppID: id,
			Name:  name,
		})
		if len(out) >= limit {
			return out
		}
	}
	if len(out) > 0 {
		return out
	}
	ids := searchAppIDRe.FindAllStringSubmatch(raw, -1)
	for _, m := range ids {
		id, err := strconv.Atoi(m[1])
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, models.SteamChartItem{Rank: len(out) + 1, AppID: id})
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (c *Client) enrichChartBoards(boards []models.SteamChartBoard, peaks map[int]int) {
	ids := uniqueChartAppIDs(boards)
	if len(ids) == 0 {
		return
	}
	named := make([]models.AppDetailItem, 0)
	for _, b := range boards {
		for _, it := range b.Items {
			if isRealAppName(it.Name) {
				named = append(named, models.AppDetailItem{AppID: it.AppID, Name: it.Name})
			}
		}
	}
	persistAppNames(named)

	// Peek only: do not run store appdetails (1 worker / ~900ms) for 200+ chart IDs.
	genreByID := map[int]models.AppGenreItem{}
	for _, g := range c.PeekGenreCache(ids, "CN") {
		genreByID[g.AppID] = g
	}

	skipPlayers := upcomingAppIDs(boards)
	playerIDs := make([]int, 0, len(ids))
	for _, id := range ids {
		if skipPlayers[id] && peaks[id] == 0 {
			continue
		}
		playerIDs = append(playerIDs, id)
	}
	currents := c.fetchCurrentPlayersMap(playerIDs)
	applyChartEnrichment(boards, peaks, genreByID, currents)
}

func applyChartEnrichment(boards []models.SteamChartBoard, peaks map[int]int, genreByID map[int]models.AppGenreItem, currents map[int]int) {
	for bi := range boards {
		for i := range boards[bi].Items {
			it := &boards[bi].Items[i]
			if g, ok := genreByID[it.AppID]; ok {
				if !isRealAppName(it.Name) && isRealAppName(g.Name) {
					it.Name = strings.TrimSpace(g.Name)
				}
				if len(g.Genres) > 0 {
					it.Tags = strings.Join(g.Genres, " / ")
				}
			}
			if !isRealAppName(it.Name) {
				if n := lookupAppName(it.AppID); isRealAppName(n) {
					it.Name = n
				}
			}
			if p, ok := peaks[it.AppID]; ok && p > 0 {
				it.PeakPlayers = p
				it.HasPeak = true
			}
			if n, ok := currents[it.AppID]; ok {
				it.CurrentPlayers = n
				it.HasCurrent = true
			}
		}
	}
}

func upcomingAppIDs(boards []models.SteamChartBoard) map[int]bool {
	out := map[int]bool{}
	inOther := map[int]bool{}
	for _, b := range boards {
		for _, it := range b.Items {
			if b.ID == "upcoming" {
				out[it.AppID] = true
			} else {
				inOther[it.AppID] = true
			}
		}
	}
	for id := range out {
		if inOther[id] {
			delete(out, id)
		}
	}
	return out
}

func uniqueChartAppIDs(boards []models.SteamChartBoard) []int {
	seen := map[int]bool{}
	out := make([]int, 0)
	for _, b := range boards {
		for _, it := range b.Items {
			if it.AppID <= 0 || seen[it.AppID] {
				continue
			}
			seen[it.AppID] = true
			out = append(out, it.AppID)
		}
	}
	return out
}

func (c *Client) fetchCurrentPlayersMap(appIDs []int) map[int]int {
	out := make(map[int]int, len(appIDs))
	ids := make([]int, 0, len(appIDs))
	for _, id := range appIDs {
		if id > 0 {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return out
	}
	var mu sync.Mutex
	gate := &startGate{}
	runIDWorkers(context.Background(), ids, playerFetchWorkers, gate, func() time.Duration {
		return playerFetchGap
	}, func(ctx context.Context, id int) error {
		n, ok := c.fetchOneCurrentPlayers(ctx, id)
		if !ok {
			return nil
		}
		mu.Lock()
		out[id] = n
		mu.Unlock()
		return nil
	}, func(int, error) {})
	return out
}

func (c *Client) fetchOneCurrentPlayers(ctx context.Context, appID int) (int, bool) {
	params := url.Values{}
	params.Set("appid", strconv.Itoa(appID))
	body, status, err := c.getJSONWithUACtx(ctx, currentPlayersURL, params, userAgent, false)
	if err != nil || status != 200 {
		return 0, false
	}
	var parsed struct {
		Response struct {
			PlayerCount int `json:"player_count"`
			Result      int `json:"result"`
		} `json:"response"`
	}
	if json.Unmarshal(body, &parsed) != nil || parsed.Response.Result != 1 {
		return 0, false
	}
	return parsed.Response.PlayerCount, true
}

func loadChartsCacheAny() (models.SteamChartsResult, time.Time, bool) {
	chartsFileMu.Lock()
	defer chartsFileMu.Unlock()
	raw, err := os.ReadFile(chartsCachePath())
	if err != nil {
		return models.SteamChartsResult{}, time.Time{}, false
	}
	var d chartsCacheFile
	if json.Unmarshal(raw, &d) != nil || d.At == "" {
		return models.SteamChartsResult{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, d.At)
	if err != nil {
		return models.SteamChartsResult{}, time.Time{}, false
	}
	total := 0
	for _, b := range d.Result.Boards {
		total += len(b.Items)
	}
	if total == 0 {
		return models.SteamChartsResult{}, time.Time{}, false
	}
	d.Result.CachedAt = d.At
	return d.Result, at, true
}

func saveChartsCache(result models.SteamChartsResult) {
	chartsFileMu.Lock()
	defer chartsFileMu.Unlock()
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	at := result.CachedAt
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
		result.CachedAt = at
	}
	result.FromCache = false
	d := chartsCacheFile{Version: 1, At: at, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(chartsCachePath(), raw, 0o600)
}
