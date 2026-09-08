package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const recentGamesURL = "https://api.steampowered.com/IPlayerService/GetRecentlyPlayedGames/v0001/"

func (c *Client) GetRecentlyPlayedGames(steamID, webKey string) (models.RecentGamesResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.RecentGamesResult{}, err
	}
	if webKey == "" {
		return models.RecentGamesResult{}, ErrWebKeyRequired
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)
	params.Set("count", "20")

	body, status, err := c.getJSON(recentGamesURL, params)
	if err != nil && status == 0 {
		return models.RecentGamesResult{}, err
	}
	if status == 403 {
		return models.RecentGamesResult{}, ErrForbidden
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.RecentGamesResult{}, err
	}

	var parsed struct {
		Response struct {
			TotalCount int `json:"total_count"`
			Games      []struct {
				AppID           int    `json:"appid"`
				Name            string `json:"name"`
				Playtime2Weeks  int    `json:"playtime_2weeks"`
				PlaytimeForever int    `json:"playtime_forever"`
				ImgIconURL      string `json:"img_icon_url"`
			} `json:"games"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.RecentGamesResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.RecentGamesResult{}
	for _, g := range parsed.Response.Games {
		result.Games = append(result.Games, models.RecentGameItem{
			AppID:           g.AppID,
			Name:            g.Name,
			Playtime2Weeks:  g.Playtime2Weeks,
			PlaytimeForever: g.PlaytimeForever,
			ImgIconURL:      g.ImgIconURL,
		})
	}
	result.Count = len(result.Games)
	if result.Count == 0 {
		result.Warning = "最近游玩列表为空，可能是游戏库未公开或近期无游玩记录"
	}
	return result, nil
}
