package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const steamLevelURL = "https://api.steampowered.com/IPlayerService/GetSteamLevel/v1/"

func (c *Client) GetSteamLevel(steamID, webKey string) (models.SteamLevelResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.SteamLevelResult{}, err
	}
	if webKey == "" {
		return models.SteamLevelResult{}, ErrWebKeyRequired
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)

	body, status, err := c.getJSON(steamLevelURL, params)
	if err != nil && status == 0 {
		return models.SteamLevelResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.SteamLevelResult{}, err
	}

	var parsed struct {
		Response struct {
			PlayerLevel *int `json:"player_level"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.SteamLevelResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	if parsed.Response.PlayerLevel == nil {
		return models.SteamLevelResult{}, fmt.Errorf("未能获取该账号等级，请确认 SteamID 是否正确")
	}
	return models.SteamLevelResult{
		SteamID:     steamID,
		PlayerLevel: *parsed.Response.PlayerLevel,
	}, nil
}
