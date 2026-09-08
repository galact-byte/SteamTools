package steam

import (
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const friendListURL = "https://api.steampowered.com/ISteamUser/GetFriendList/v0001/"

func (c *Client) GetFriendList(steamID, webKey string) (models.FriendsResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.FriendsResult{}, err
	}
	if webKey == "" {
		return models.FriendsResult{}, ErrWebKeyRequired
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)
	params.Set("relationship", "friend")

	body, status, err := c.getJSON(friendListURL, params)
	if err != nil && status == 0 {
		return models.FriendsResult{}, err
	}
	if status == 401 || status == 403 {
		return models.FriendsResult{Warning: "账号资料私有，无法获取数据"}, nil
	}
	if status < 200 || status >= 300 {
		return models.FriendsResult{}, fmt.Errorf("请求失败 (HTTP %d)", status)
	}

	var parsed struct {
		FriendsList struct {
			Friends []struct {
				SteamID      string `json:"steamid"`
				Relationship string `json:"relationship"`
			} `json:"friends"`
		} `json:"friendslist"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.FriendsResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	friendIDs := make([]string, 0, len(parsed.FriendsList.Friends))
	for _, f := range parsed.FriendsList.Friends {
		friendIDs = append(friendIDs, f.SteamID)
	}
	if len(friendIDs) == 0 {
		return models.FriendsResult{Warning: "好友列表为空"}, nil
	}

	profiles, err := c.getPlayerSummariesBatch(friendIDs, webKey)
	if err != nil {
		return models.FriendsResult{}, err
	}

	result := models.FriendsResult{}
	for _, id := range friendIDs {
		p, ok := profiles[id]
		if !ok {
			p = models.PlayerProfile{SteamID: id, PersonaName: id}
		}
		result.Friends = append(result.Friends, models.FriendItem{
			SteamID:     p.SteamID,
			PersonaName: p.PersonaName,
			AvatarFull:  p.AvatarFull,
		})
	}
	result.Count = len(result.Friends)
	return result, nil
}
