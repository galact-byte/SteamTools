package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const currentPlayersURL = "https://api.steampowered.com/ISteamUserStats/GetNumberOfCurrentPlayers/v1/"

func (c *Client) GetNumberOfCurrentPlayers(appID int) (models.PlayersOnlineResult, error) {
	if appID <= 0 {
		return models.PlayersOnlineResult{}, fmt.Errorf("AppID 无效")
	}

	params := url.Values{}
	params.Set("appid", fmt.Sprintf("%d", appID))

	body, status, err := c.getJSON(currentPlayersURL, params)
	if err != nil && status == 0 {
		return models.PlayersOnlineResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.PlayersOnlineResult{}, err
	}

	var parsed struct {
		Response struct {
			PlayerCount int `json:"player_count"`
			Result      int `json:"result"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.PlayersOnlineResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.PlayersOnlineResult{
		AppID:       appID,
		PlayerCount: parsed.Response.PlayerCount,
	}
	if parsed.Response.Result != 1 {
		result.Warning = "无法获取在线人数，游戏可能不存在"
	}
	return result, nil
}
