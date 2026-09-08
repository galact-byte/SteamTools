package steam

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"SteamTools/internal/models"
)

const playerBansURL = "https://api.steampowered.com/ISteamUser/GetPlayerBans/v1/"

type steamBanRange struct {
	AppIDMin     int   `json:"AppIdMin"`
	AppIDMax     int   `json:"AppIdMax"`
	BanStartTime int64 `json:"BanStartTime"`
	BanType      int   `json:"BanType"`
}

func (c *Client) GetPlayerBans(steamID, webKey string) (models.BansResult, error) {
	return c.fetchPlayerBans(steamID, webKey, false)
}

func (c *Client) RefreshPlayerBans(steamID, webKey string) (models.BansResult, error) {
	return c.fetchPlayerBans(steamID, webKey, true)
}

func (c *Client) fetchPlayerBans(steamID, webKey string, force bool) (models.BansResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.BansResult{}, err
	}
	if strings.TrimSpace(webKey) == "" {
		return models.BansResult{}, ErrWebKeyRequired
	}
	if !force {
		if hit, ok := peekBanCache(steamID); ok {
			hit.FromCache = true
			return hit, nil
		}
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamids", steamID)
	params.Set("format", "json")
	logURL := playerBansURL + "?steamids=" + steamID + "&key=[已脱敏]&format=json"

	body, status, err := c.getJSON(playerBansURL, params)
	if err != nil && status == 0 {
		return models.BansResult{}, fmt.Errorf("%w: %s %v", ErrBansUnavailable, logURL, err)
	}
	if status == 403 {
		return models.BansResult{}, ErrForbidden
	}
	if status == 429 {
		return models.BansResult{}, ErrRateLimited
	}
	if status == 400 || status == 404 || status < 200 || status >= 300 {
		return models.BansResult{}, fmt.Errorf("%w: HTTP %d %s", ErrBansUnavailable, status, logURL)
	}

	var parsed struct {
		Players []struct {
			SteamID          string          `json:"SteamId"`
			CommunityBanned  bool            `json:"CommunityBanned"`
			VACBanned        bool            `json:"VACBanned"`
			NumberOfVACBans  int             `json:"NumberOfVACBans"`
			DaysSinceLastBan int             `json:"DaysSinceLastBan"`
			NumberOfGameBans int             `json:"NumberOfGameBans"`
			EconomyBan       string          `json:"EconomyBan"`
			Bans             []steamBanRange `json:"bans"`
		} `json:"players"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.BansResult{}, fmt.Errorf("%w: %s 响应解析失败 %v", ErrBansUnavailable, logURL, err)
	}
	if len(parsed.Players) == 0 {
		return models.BansResult{Warning: "未找到该账号的封禁信息"}, nil
	}

	p := parsed.Players[0]
	sid := strings.TrimSpace(p.SteamID)
	if sid == "" {
		sid = steamID
	}
	info := models.BanInfo{
		SteamID:          sid,
		CommunityBanned:  p.CommunityBanned,
		VACBanned:        p.VACBanned,
		NumberOfVACBans:  p.NumberOfVACBans,
		DaysSinceLastBan: p.DaysSinceLastBan,
		NumberOfGameBans: p.NumberOfGameBans,
		EconomyBan:       economyBanLabel(p.EconomyBan),
		GameBans:         parseGameBanItems(p.Bans),
		CachedAt:         time.Now().UTC().Format(time.RFC3339),
	}
	c.fillBanGameNames(&info)
	if summary, serr := c.GetPlayerSummary(steamID, webKey); serr == nil {
		info.PersonaName = strings.TrimSpace(summary.Profile.PersonaName)
	}
	result := models.BansResult{Ban: info}
	persistBanCache(steamID, result)
	return result, nil
}

func economyBanLabel(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "none":
		return "无"
	case "probation":
		return "观察期"
	case "banned":
		return "已封禁"
	default:
		return raw
	}
}

func parseGameBanItems(raw []steamBanRange) []models.GameBanItem {
	out := make([]models.GameBanItem, 0, len(raw))
	seen := map[int]bool{}
	for _, b := range raw {
		id := b.AppIDMin
		if id <= 0 {
			id = b.AppIDMax
		}
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		item := models.GameBanItem{
			AppID:   id,
			BanType: gameBanTypeLabel(b.BanType),
		}
		if b.BanStartTime > 0 {
			item.BanStart = time.Unix(b.BanStartTime, 0).Format("2006-01-02")
		}
		out = append(out, item)
	}
	return out
}

func gameBanTypeLabel(t int) string {
	switch t {
	case 1:
		return "VAC"
	case 2:
		return "游戏封禁"
	default:
		return "封禁"
	}
}

func (c *Client) fillBanGameNames(info *models.BanInfo) {
	if info == nil || len(info.GameBans) == 0 {
		return
	}
	missing := make([]int, 0)
	for i := range info.GameBans {
		name := lookupAppName(info.GameBans[i].AppID)
		if isRealAppName(name) {
			info.GameBans[i].Name = name
			continue
		}
		missing = append(missing, info.GameBans[i].AppID)
	}
	if len(missing) == 0 {
		return
	}
	names, err := c.fetchAppNames(missing, "CN")
	if err != nil {
		return
	}
	for i := range info.GameBans {
		if info.GameBans[i].Name != "" {
			continue
		}
		if n := names[info.GameBans[i].AppID]; isRealAppName(n) {
			info.GameBans[i].Name = n
		}
	}
}
