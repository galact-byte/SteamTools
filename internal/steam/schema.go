package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const (
	schemaURL        = "https://api.steampowered.com/ISteamUserStats/GetSchemaForGame/v2/"
	playerAchieveURL = "https://api.steampowered.com/ISteamUserStats/GetPlayerAchievements/v0001/"
)

func (c *Client) GetGameAchievements(steamID, webKey string, appID int) (models.AchievementsResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.AchievementsResult{}, err
	}
	if webKey == "" {
		return models.AchievementsResult{}, ErrWebKeyRequired
	}
	if appID <= 0 {
		return models.AchievementsResult{}, fmt.Errorf("AppID 无效")
	}

	schema, gameName, schemaErr := c.fetchAchievementSchema(webKey, appID)
	playerMap, pGameName, playerErr := c.fetchPlayerAchievements(steamID, webKey, appID)

	result := models.AchievementsResult{AppID: appID}
	if pGameName != "" {
		result.GameName = pGameName
	} else {
		result.GameName = gameName
	}

	if schemaErr != nil && playerErr != nil {
		return models.AchievementsResult{}, schemaErr
	}
	if len(schema) == 0 && len(playerMap) == 0 {
		result.Warning = "无法获取成就数据，游戏可能不支持成就或账号统计未公开"
		return result, nil
	}

	if len(schema) > 0 {
		for _, def := range schema {
			p := playerMap[def.APIName]
			item := models.AchievementItem{
				APIName:     def.APIName,
				DisplayName: def.DisplayName,
				Description: def.Description,
				Icon:        def.Icon,
				IconGray:    def.IconGray,
				Hidden:      def.Hidden,
				Achieved:    p.Achieved,
				UnlockTime:  p.UnlockTime,
			}
			result.Achievements = append(result.Achievements, item)
			if item.Achieved {
				result.UnlockedCount++
			}
		}
	} else {
		for name, p := range playerMap {
			item := models.AchievementItem{
				APIName:    name,
				Achieved:   p.Achieved,
				UnlockTime: p.UnlockTime,
			}
			result.Achievements = append(result.Achievements, item)
			if item.Achieved {
				result.UnlockedCount++
			}
		}
	}
	result.TotalCount = len(result.Achievements)
	if playerErr != nil && result.Warning == "" {
		result.Warning = "玩家成就可能未公开，仅展示成就定义"
	}
	return result, nil
}

type schemaDef struct {
	APIName     string
	DisplayName string
	Description string
	Icon        string
	IconGray    string
	Hidden      bool
}

type playerAch struct {
	Achieved   bool
	UnlockTime string
}

func (c *Client) fetchAchievementSchema(webKey string, appID int) ([]schemaDef, string, error) {
	params := url.Values{}
	params.Set("key", webKey)
	params.Set("appid", fmt.Sprintf("%d", appID))
	params.Set("l", "schinese")

	body, status, err := c.getJSON(schemaURL, params)
	if err != nil && status == 0 {
		return nil, "", err
	}
	if status == 403 {
		return nil, "", ErrForbidden
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, "", err
	}

	var parsed struct {
		Game struct {
			GameName           string `json:"gameName"`
			AvailableGameStats struct {
				Achievements []struct {
					Name        string `json:"name"`
					DisplayName string `json:"displayName"`
					Description string `json:"description"`
					Icon        string `json:"icon"`
					IconGray    string `json:"icongray"`
					Hidden      int    `json:"hidden"`
				} `json:"achievements"`
			} `json:"availableGameStats"`
		} `json:"game"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	out := make([]schemaDef, 0, len(parsed.Game.AvailableGameStats.Achievements))
	for _, a := range parsed.Game.AvailableGameStats.Achievements {
		out = append(out, schemaDef{
			APIName:     a.Name,
			DisplayName: a.DisplayName,
			Description: a.Description,
			Icon:        a.Icon,
			IconGray:    a.IconGray,
			Hidden:      a.Hidden == 1,
		})
	}
	return out, parsed.Game.GameName, nil
}

func (c *Client) fetchPlayerAchievements(steamID, webKey string, appID int) (map[string]playerAch, string, error) {
	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)
	params.Set("appid", fmt.Sprintf("%d", appID))

	body, status, err := c.getJSON(playerAchieveURL, params)
	if err != nil && status == 0 {
		return nil, "", err
	}
	if status == 403 {
		return nil, "", ErrForbidden
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, "", err
	}

	var parsed struct {
		PlayerStats struct {
			GameName     string `json:"gameName"`
			Success      bool   `json:"success"`
			Error        string `json:"error"`
			Achievements []struct {
				APIName    string `json:"apiname"`
				Achieved   int    `json:"achieved"`
				UnlockTime int    `json:"unlocktime"`
			} `json:"achievements"`
		} `json:"playerstats"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, "", fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	if !parsed.PlayerStats.Success {
		msg := parsed.PlayerStats.Error
		if msg == "" {
			msg = "玩家成就未公开"
		}
		return nil, parsed.PlayerStats.GameName, fmt.Errorf("%s", msg)
	}

	out := make(map[string]playerAch, len(parsed.PlayerStats.Achievements))
	for _, a := range parsed.PlayerStats.Achievements {
		out[a.APIName] = playerAch{
			Achieved:   a.Achieved == 1,
			UnlockTime: formatUnixTime(a.UnlockTime),
		}
	}
	return out, parsed.PlayerStats.GameName, nil
}
