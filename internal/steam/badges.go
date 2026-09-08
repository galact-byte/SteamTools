package steam

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"time"

	"SteamTools/internal/models"
)

const badgesURL = "https://api.steampowered.com/IPlayerService/GetBadges/v1/"

func (c *Client) GetBadges(steamID, webKey string) (models.BadgesResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.BadgesResult{}, err
	}
	if webKey == "" {
		return models.BadgesResult{}, ErrWebKeyRequired
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)

	body, status, err := c.getJSON(badgesURL, params)
	if err != nil && status == 0 {
		return models.BadgesResult{}, err
	}
	if status == 403 {
		return models.BadgesResult{}, ErrForbidden
	}
	if status < 200 || status >= 300 {
		return models.BadgesResult{}, fmt.Errorf("请求失败 (HTTP %d)", status)
	}

	var parsed struct {
		Response struct {
			PlayerXP                   int `json:"player_xp"`
			PlayerLevel                int `json:"player_level"`
			PlayerXPNeededToLevelUp    int `json:"player_xp_needed_to_level_up"`
			PlayerXPNeededCurrentLevel int `json:"player_xp_needed_current_level"`
			Badges                     []struct {
				BadgeID         int         `json:"badgeid"`
				AppID           int         `json:"appid"`
				Level           int         `json:"level"`
				CompletionTime  int         `json:"completion_time"`
				XP              int         `json:"xp"`
				Scarcity        int         `json:"scarcity"`
				BorderColor     int         `json:"border_color"`
				CommunityItemID interface{} `json:"communityitemid"`
			} `json:"badges"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.BadgesResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.BadgesResult{
		PlayerLevel:                parsed.Response.PlayerLevel,
		PlayerXP:                   parsed.Response.PlayerXP,
		PlayerXPNeededToLevelUp:    parsed.Response.PlayerXPNeededToLevelUp,
		PlayerXPNeededCurrentLevel: parsed.Response.PlayerXPNeededCurrentLevel,
	}
	if len(parsed.Response.Badges) == 0 && parsed.Response.PlayerLevel == 0 {
		result.Warning = "未获取到徽章数据，账号资料可能未公开"
		return result, nil
	}

	for _, b := range parsed.Response.Badges {
		item := models.BadgeItem{
			BadgeID:         b.BadgeID,
			AppID:           b.AppID,
			Level:           b.Level,
			XP:              b.XP,
			Scarcity:        b.Scarcity,
			BorderColor:     b.BorderColor,
			CommunityItemID: flexIDString(b.CommunityItemID),
		}
		if b.CompletionTime > 0 {
			item.CompletionTime = time.Unix(int64(b.CompletionTime), 0).Format("2006-01-02")
		}
		result.Badges = append(result.Badges, item)
	}
	result.Count = len(result.Badges)
	return result, nil
}

func flexIDString(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		return strconv.FormatInt(int64(t), 10)
	case json.Number:
		return t.String()
	default:
		return fmt.Sprint(t)
	}
}
