package steam

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/httpx"
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	bannedGamesURL     = "https://bannedgames.netlify.app/cache/games.db"
	bannedGamesReferer = "https://bannedgames.netlify.app/"
	bannedGamesTTL     = 2 * time.Hour
	bannedGamesVersion = 1
	bannedGamesFetchTO = 3 * time.Minute
	bannedGamesTries   = 3
)

var (
	ErrBannedGamesUnavailable = errors.New("封禁下架目录获取失败，请检查代理或稍后重试")
	errBannedGamesEmpty       = errors.New("empty")
	bannedGamesMu             sync.Mutex
)

type bannedGamesCacheFile struct {
	Version int                      `json:"version"`
	At      string                   `json:"at"`
	Result  models.BannedGamesResult `json:"result"`
}

type bannedGamesRawFile struct {
	PrefixImg   string          `json:"prefix_img"`
	PrefixVid   string          `json:"prefix_vid"`
	PrefixMovie string          `json:"prefix_movie"`
	Games       []bannedGameRaw `json:"games"`
}

type bannedGameRaw struct {
	AppID            int      `json:"appid"`
	Name             string   `json:"name"`
	Developer        string   `json:"developer"`
	Publisher        string   `json:"publisher"`
	Links            []string `json:"links"`
	Status           string   `json:"status"`
	Notes            string   `json:"notes"`
	Date             string   `json:"date"`
	AltNames         []string `json:"alt_names"`
	HeaderImage      string   `json:"header_image"`
	CapsuleImage     string   `json:"capsule_image"`
	LibraryImage     string   `json:"library_image"`
	LogoImage        string   `json:"logo_image"`
	PageBgImage      string   `json:"page_bg_image"`
	HeroCapsuleImage string   `json:"hero_capsule_image"`
	LibraryHeroImage string   `json:"library_hero_image"`
	Video            []string `json:"video"`
	Screenshots      []string `json:"screenshots"`
}

type bannedPrefixSet struct {
	F string
	V string
	M string
}

type bannedCodeName struct {
	Code string
	File string
}

var bannedFieldVariants = map[string][]bannedCodeName{
	"header_image": {
		{Code: "he2", File: "library_header_2x.jpg"},
		{Code: "hi2", File: "header_2x.jpg"},
		{Code: "hi", File: "header.jpg"},
		{Code: "he", File: "library_header.jpg"},
	},
	"capsule_image": {
		{Code: "ci", File: "capsule_616x353.jpg"},
	},
	"library_image": {
		{Code: "li", File: "library_600x900_2x.jpg"},
		{Code: "li2", File: "library_capsule_2x.jpg"},
	},
	"logo_image": {
		{Code: "lo", File: "logo_2x.png"},
	},
	"page_bg_image": {
		{Code: "pb", File: "page_bg_raw.jpg"},
	},
	"hero_capsule_image": {
		{Code: "hc", File: "hero_capsule_2x.jpg"},
		{Code: "hc2", File: "hero_capsule.jpg"},
	},
	"library_hero_image": {
		{Code: "lh", File: "library_hero_2x.jpg"},
		{Code: "lh2", File: "library_hero.jpg"},
	},
}

func bannedGamesPath() string {
	return filepath.Join(settings.ConfigDir(), "banned_games.json")
}

func (c *Client) PeekBannedGames() models.BannedGamesResult {
	cached, at, ok := loadBannedGamesCache()
	if !ok {
		return models.BannedGamesResult{}
	}
	return stampBannedGames(cached, at, true)
}

func (c *Client) GetBannedGames() (models.BannedGamesResult, error) {
	result, err := c.fetchBannedGames()
	if err != nil {
		cached, at, ok := loadBannedGamesCache()
		if ok {
			out := stampBannedGames(cached, at, true)
			out.Warning = "网络不可用，已显示过期缓存"
			return out, nil
		}
		return models.BannedGamesResult{}, ErrBannedGamesUnavailable
	}
	saveBannedGamesCache(result)
	return stampBannedGames(result, time.Now(), false), nil
}

func (c *Client) PeekBannedGameDetail(id string) models.BannedGameDetailResult {
	id = strings.TrimSpace(id)
	cached, at, ok := loadBannedGamesCache()
	if !ok {
		return models.BannedGameDetailResult{}
	}
	it, found := findBannedGame(cached.Items, id)
	if !found {
		return models.BannedGameDetailResult{}
	}
	return stampBannedGameDetail(it, at, true)
}

func (c *Client) GetBannedGameDetail(id string) (models.BannedGameDetailResult, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.BannedGameDetailResult{}, ErrBannedGamesUnavailable
	}
	cached, at, ok := loadBannedGamesCache()
	if ok {
		if it, found := findBannedGame(cached.Items, id); found {
			if time.Since(at) <= bannedGamesTTL {
				return stampBannedGameDetail(it, at, true), nil
			}
		}
	}
	list, err := c.GetBannedGames()
	if err != nil && list.Total == 0 && len(list.Items) == 0 {
		return models.BannedGameDetailResult{}, ErrBannedGamesUnavailable
	}
	cached, at, ok = loadBannedGamesCache()
	if !ok {
		if list.Warning != "" {
			return models.BannedGameDetailResult{Warning: list.Warning}, ErrBannedGamesUnavailable
		}
		return models.BannedGameDetailResult{}, ErrBannedGamesUnavailable
	}
	it, found := findBannedGame(cached.Items, id)
	if !found {
		return models.BannedGameDetailResult{}, ErrBannedGamesUnavailable
	}
	out := stampBannedGameDetail(it, at, list.FromCache)
	out.Warning = list.Warning
	return out, nil
}

func (c *Client) fetchBannedGames() (models.BannedGamesResult, error) {
	body, err := c.fetchBannedGamesJSON()
	if err != nil {
		return models.BannedGamesResult{}, err
	}
	result, err := parseBannedGamesJSON(body)
	if err != nil {
		return models.BannedGamesResult{}, err
	}
	return result, nil
}

func (c *Client) fetchBannedGamesJSON() ([]byte, error) {
	var last error
	for i := 0; i < bannedGamesTries; i++ {
		waitBrowseKind("bannedgames")
		body, err := fetchBannedGamesOnce()
		if err != nil {
			last = err
			continue
		}
		if json.Valid(body) {
			return body, nil
		}
		last = errBannedGamesEmpty
	}
	if last == nil {
		return nil, ErrBannedGamesUnavailable
	}
	return nil, last
}

func fetchBannedGamesOnce() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), bannedGamesFetchTO)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, bannedGamesURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")
	req.Header.Set("User-Agent", storeBrowserUA)
	req.Header.Set("Referer", bannedGamesReferer)
	req.Header.Set("Origin", "https://bannedgames.netlify.app")
	cli := *httpx.Client()
	cli.Timeout = bannedGamesFetchTO
	resp, err := cli.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || len(body) == 0 {
		return nil, ErrBannedGamesUnavailable
	}
	return body, nil
}

func parseBannedGamesJSON(body []byte) (models.BannedGamesResult, error) {
	var raw bannedGamesRawFile
	if json.Unmarshal(body, &raw) != nil || len(raw.Games) == 0 {
		return models.BannedGamesResult{}, errBannedGamesEmpty
	}
	px := bannedPrefixSet{
		F: bannedJoinPrefix(raw.PrefixImg, "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/"),
		V: bannedJoinPrefix(raw.PrefixVid, "https://video.fastly.steamstatic.com/store_trailers/"),
		M: bannedJoinPrefix(raw.PrefixMovie, "https://shared.fastly.steamstatic.com/store_item_assets/steam/apps/"),
	}
	items := make([]models.BannedGameItem, 0, len(raw.Games))
	var removed, unreleased, unpublished, delisted, available int
	seen := map[string]int{}
	for i, g := range raw.Games {
		it := expandBannedGame(g, i, px)
		if n := seen[it.ID]; n > 0 {
			it.ID = it.ID + "-" + strconv.Itoa(i)
		}
		seen[it.ID]++
		switch strings.ToLower(it.Status) {
		case "removed":
			removed++
		case "unreleased":
			unreleased++
		case "unpublished":
			unpublished++
		case "delisted":
			delisted++
		case "available":
			available++
		}
		items = append(items, it)
	}
	return models.BannedGamesResult{
		Items:       items,
		Total:       len(items),
		Removed:     removed,
		Unreleased:  unreleased,
		Unpublished: unpublished,
		Delisted:    delisted,
		Available:   available,
		CachedAt:    time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func expandBannedGame(g bannedGameRaw, index int, px bannedPrefixSet) models.BannedGameItem {
	appID := g.AppID
	id := "i" + strconv.Itoa(index)
	if appID > 0 {
		id = strconv.Itoa(appID)
	}
	it := models.BannedGameItem{
		ID:               id,
		AppID:            appID,
		Name:             strings.TrimSpace(g.Name),
		Developer:        strings.TrimSpace(g.Developer),
		Publisher:        strings.TrimSpace(g.Publisher),
		Status:           strings.ToLower(strings.TrimSpace(g.Status)),
		Date:             strings.TrimSpace(g.Date),
		Notes:            strings.TrimSpace(g.Notes),
		AltNames:         bannedCleanStrings(g.AltNames),
		HeaderImage:      bannedExpand(g.HeaderImage, "header_image", appID, px),
		CapsuleImage:     bannedExpand(g.CapsuleImage, "capsule_image", appID, px),
		LibraryImage:     bannedExpand(g.LibraryImage, "library_image", appID, px),
		LogoImage:        bannedExpand(g.LogoImage, "logo_image", appID, px),
		PageBgImage:      bannedExpand(g.PageBgImage, "page_bg_image", appID, px),
		HeroCapsuleImage: bannedExpand(g.HeroCapsuleImage, "hero_capsule_image", appID, px),
		LibraryHeroImage: bannedExpand(g.LibraryHeroImage, "library_hero_image", appID, px),
		Screenshots:      bannedExpandList(g.Screenshots, "screenshots", appID, px),
		Videos:           bannedExpandList(g.Video, "video", appID, px),
		Links:            bannedExpandList(g.Links, "links", appID, px),
	}
	if appID > 0 {
		it.SteamURL = "https://store.steampowered.com/app/" + strconv.Itoa(appID)
		it.SourceURL = bannedGamesReferer + "#appid-" + strconv.Itoa(appID)
	} else {
		it.SourceURL = bannedGamesReferer
	}
	return it
}

func bannedExpandList(in []string, field string, appID int, px bannedPrefixSet) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, s := range in {
		u := bannedExpand(s, field, appID, px)
		if u == "" || seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
	}
	if field == "video" {
		bannedPreferMPD(out)
	}
	return out
}

func bannedPreferMPD(urls []string) {
	for i := 0; i < len(urls); i++ {
		if !strings.HasSuffix(urls[i], ".mpd") {
			continue
		}
		if i == 0 {
			return
		}
		u := urls[i]
		copy(urls[1:i+1], urls[0:i])
		urls[0] = u
		return
	}
}

func bannedExpand(short, field string, appID int, px bannedPrefixSet) string {
	short = strings.TrimSpace(short)
	if short == "" {
		return ""
	}
	if strings.HasPrefix(short, "http://") || strings.HasPrefix(short, "https://") {
		return short
	}
	if field == "links" {
		if short == "sc" && appID > 0 {
			return "https://steamcommunity.com/app/" + strconv.Itoa(appID) + "/"
		}
		if short == "sd" && appID > 0 {
			return "https://steamdb.info/app/" + strconv.Itoa(appID) + "/"
		}
		return short
	}
	if variants, ok := bannedFieldVariants[field]; ok {
		code, hash := short, ""
		if i := strings.IndexByte(short, ':'); i >= 0 {
			code = short[:i]
			hash = short[i+1:]
		}
		for _, v := range variants {
			if v.Code != code {
				continue
			}
			base := px.F + strconv.Itoa(appID) + "/"
			if hash != "" {
				return base + hash + "/" + v.File
			}
			return base + v.File
		}
	}
	if field == "screenshots" && strings.HasPrefix(short, "f:") {
		rest := short[2:]
		if !strings.HasSuffix(strings.ToLower(rest), ".jpg") {
			rest += ".jpg"
		}
		return px.F + strconv.Itoa(appID) + "/" + rest
	}
	if field == "video" && strings.HasPrefix(short, "v:") {
		path := short[2:]
		if strings.Count(path, "/") >= 3 {
			return px.V + path
		}
		return px.V + strconv.Itoa(appID) + "/" + path + "/dash_av1.mpd"
	}
	if i := strings.IndexByte(short, ':'); i >= 0 {
		p, path := short[:i], short[i+1:]
		switch p {
		case "f":
			return px.F + path
		case "v":
			return px.V + path
		case "m":
			return px.M + path
		}
	}
	return short
}

func bannedJoinPrefix(v, fallback string) string {
	s := strings.TrimSpace(v)
	if s == "" {
		s = fallback
	}
	if !strings.HasSuffix(s, "/") {
		s += "/"
	}
	return s
}

func bannedCleanStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		out = append(out, s)
	}
	return out
}

func slimBannedItems(items []models.BannedGameItem) []models.BannedGameItem {
	out := make([]models.BannedGameItem, len(items))
	for i, it := range items {
		it.Screenshots = nil
		it.Videos = nil
		it.LibraryImage = ""
		it.LogoImage = ""
		it.PageBgImage = ""
		it.HeroCapsuleImage = ""
		it.LibraryHeroImage = ""
		it.Links = nil
		out[i] = it
	}
	return out
}

func stampBannedGames(r models.BannedGamesResult, at time.Time, fromCache bool) models.BannedGamesResult {
	r.Items = slimBannedItems(r.Items)
	r.FromCache = fromCache
	r.CacheExpired = time.Since(at) > bannedGamesTTL
	r.CachedAt = at.UTC().Format(time.RFC3339)
	r.Total = len(r.Items)
	return r
}

func stampBannedGameDetail(it models.BannedGameItem, at time.Time, fromCache bool) models.BannedGameDetailResult {
	return models.BannedGameDetailResult{
		BannedGameItem: it,
		CachedAt:       at.UTC().Format(time.RFC3339),
		FromCache:      fromCache,
		CacheExpired:   time.Since(at) > bannedGamesTTL,
	}
}

func findBannedGame(items []models.BannedGameItem, id string) (models.BannedGameItem, bool) {
	id = strings.TrimSpace(id)
	if id == "" {
		return models.BannedGameItem{}, false
	}
	for _, it := range items {
		if it.ID == id {
			return it, true
		}
	}
	if n, err := strconv.Atoi(id); err == nil && n > 0 {
		for _, it := range items {
			if it.AppID == n {
				return it, true
			}
		}
	}
	return models.BannedGameItem{}, false
}

func loadBannedGamesCache() (models.BannedGamesResult, time.Time, bool) {
	bannedGamesMu.Lock()
	defer bannedGamesMu.Unlock()
	raw, err := os.ReadFile(bannedGamesPath())
	if err != nil {
		return models.BannedGamesResult{}, time.Time{}, false
	}
	var d bannedGamesCacheFile
	if json.Unmarshal(raw, &d) != nil || d.Version < bannedGamesVersion || len(d.Result.Items) == 0 {
		return models.BannedGamesResult{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, d.At)
	if err != nil {
		at, err = time.Parse(time.RFC3339, d.Result.CachedAt)
		if err != nil {
			return models.BannedGamesResult{}, time.Time{}, false
		}
	}
	return d.Result, at, true
}

func saveBannedGamesCache(result models.BannedGamesResult) {
	bannedGamesMu.Lock()
	defer bannedGamesMu.Unlock()
	if result.CachedAt == "" {
		result.CachedAt = time.Now().UTC().Format(time.RFC3339)
	}
	raw, err := json.Marshal(bannedGamesCacheFile{Version: bannedGamesVersion, At: result.CachedAt, Result: result})
	if err != nil {
		return
	}
	_ = os.WriteFile(bannedGamesPath(), raw, 0o600)
}

func countBannedGamesCache() int {
	return extraCacheOp(&bannedGamesMu, bannedGamesPath(), false, false)
}

func clearBannedGamesCache() int {
	return extraCacheOp(&bannedGamesMu, bannedGamesPath(), false, true)
}
