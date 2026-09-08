package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const userStatsURL = "https://api.steampowered.com/ISteamUserStats/GetUserStatsForGame/v0002/"

func (c *Client) GetUserStatsForGame(steamID, webKey string, appID int) (models.GameStatsResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.GameStatsResult{}, err
	}
	if webKey == "" {
		return models.GameStatsResult{}, ErrWebKeyRequired
	}
	if appID <= 0 {
		return models.GameStatsResult{}, fmt.Errorf("AppID 无效")
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)
	params.Set("appid", fmt.Sprintf("%d", appID))

	body, status, err := c.getJSON(userStatsURL, params)
	if err != nil && status == 0 {
		return models.GameStatsResult{}, err
	}
	if status == 403 {
		return models.GameStatsResult{}, ErrForbidden
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.GameStatsResult{}, err
	}

	var parsed struct {
		PlayerStats struct {
			GameName string `json:"gameName"`
			Success  bool   `json:"success"`
			Error    string `json:"error"`
			Stats    []struct {
				Name  string  `json:"name"`
				Value float64 `json:"value"`
			} `json:"stats"`
		} `json:"playerstats"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.GameStatsResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.GameStatsResult{
		AppID:    appID,
		GameName: parsed.PlayerStats.GameName,
	}
	if !parsed.PlayerStats.Success {
		msg := parsed.PlayerStats.Error
		if msg == "" {
			msg = "该游戏不支持统计数据，或账号游戏统计未公开"
		}
		result.Warning = msg
		return result, nil
	}
	if len(parsed.PlayerStats.Stats) == 0 {
		result.Warning = "该游戏无可用统计数据"
		return result, nil
	}
	for _, s := range parsed.PlayerStats.Stats {
		val := s.Value
		display := fmt.Sprintf("%g", val)
		if val == float64(int64(val)) {
			display = fmt.Sprintf("%d", int64(val))
		}
		result.Stats = append(result.Stats, models.StatItem{
			Name:  s.Name,
			Value: display,
		})
	}
	result.Count = len(result.Stats)
	return result, nil
}
