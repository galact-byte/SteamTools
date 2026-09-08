package steam

import (
	"encoding/json"
	"fmt"
	"net/url"
	"time"

	"SteamTools/internal/models"
)

const playerSummariesURL = "https://api.steampowered.com/ISteamUser/GetPlayerSummaries/v0002/"

var personaStates = map[int]string{
	0: "离线", 1: "在线", 2: "忙碌", 3: "离开", 4: "打盹",
	5: "想交易", 6: "想玩游戏",
}

func (c *Client) GetPlayerSummary(steamID, webKey string) (models.ProfileResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.ProfileResult{}, err
	}
	if webKey == "" {
		return models.ProfileResult{}, ErrWebKeyRequired
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamids", steamID)

	body, status, err := c.getJSON(playerSummariesURL, params)
	if err != nil && status == 0 {
		return models.ProfileResult{}, err
	}
	if status == 403 {
		return models.ProfileResult{}, ErrForbidden
	}
	if status < 200 || status >= 300 {
		return models.ProfileResult{}, fmt.Errorf("请求失败 (HTTP %d)", status)
	}

	var parsed struct {
		Response struct {
			Players []struct {
				SteamID                  string `json:"steamid"`
				PersonaName              string `json:"personaname"`
				AvatarFull               string `json:"avatarfull"`
				TimeCreated              int    `json:"timecreated"`
				PersonaState             int    `json:"personastate"`
				CommunityVisibilityState int    `json:"communityvisibilitystate"`
			} `json:"players"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.ProfileResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.ProfileResult{}
	if len(parsed.Response.Players) == 0 {
		result.Warning = "未找到用户资料，账号可能不存在或资料未公开"
		return result, nil
	}

	p := parsed.Response.Players[0]
	result.Profile = models.PlayerProfile{
		SteamID:     p.SteamID,
		PersonaName: p.PersonaName,
		AvatarFull:  p.AvatarFull,
		OnlineState: personaStates[p.PersonaState],
		IsPublic:    p.CommunityVisibilityState == 3,
	}
	if p.TimeCreated > 0 {
		result.Profile.TimeCreated = time.Unix(int64(p.TimeCreated), 0).Format("2006-01-02")
	}
	if !result.Profile.IsPublic {
		result.Warning = "账号资料未完全公开，部分信息可能不可用"
	}
	return result, nil
}

func (c *Client) getPlayerSummariesBatch(steamIDs []string, webKey string) (map[string]models.PlayerProfile, error) {
	if len(steamIDs) == 0 {
		return map[string]models.PlayerProfile{}, nil
	}
	out := make(map[string]models.PlayerProfile, len(steamIDs))
	for i := 0; i < len(steamIDs); i += summariesBatch {
		end := i + summariesBatch
		if end > len(steamIDs) {
			end = len(steamIDs)
		}
		batch := steamIDs[i:end]
		params := url.Values{}
		params.Set("key", webKey)
		params.Set("steamids", joinSteamIDs(batch))

		body, status, err := c.getJSON(playerSummariesURL, params)
		if err != nil && status == 0 {
			return nil, err
		}
		if status == 403 {
			return nil, ErrForbidden
		}
		if status < 200 || status >= 300 {
			return nil, fmt.Errorf("请求失败 (HTTP %d)", status)
		}

		var parsed struct {
			Response struct {
				Players []struct {
					SteamID     string `json:"steamid"`
					PersonaName string `json:"personaname"`
					AvatarFull  string `json:"avatarfull"`
				} `json:"players"`
			} `json:"response"`
		}
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrNetwork, err)
		}
		for _, p := range parsed.Response.Players {
			out[p.SteamID] = models.PlayerProfile{
				SteamID:     p.SteamID,
				PersonaName: p.PersonaName,
				AvatarFull:  p.AvatarFull,
			}
		}
	}
	return out, nil
}
