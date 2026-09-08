package steam

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"SteamTools/internal/models"
)

const ownedGamesURL = "https://api.steampowered.com/IPlayerService/GetOwnedGames/v0001/"

type ownedGamesResponse struct {
	Response struct {
		GameCount int `json:"game_count"`
		Games     []struct {
			AppID           int    `json:"appid"`
			Name            string `json:"name"`
			PlaytimeForever int    `json:"playtime_forever"`
			ImgIconURL      string `json:"img_icon_url"`
			RtimeLastPlayed int    `json:"rtime_last_played"`
			ParentAppID     int    `json:"parent_appid"`
		} `json:"games"`
	} `json:"response"`
}

func (c *Client) GetOwnedGames(steamID, webKey, cc string) (models.OwnedGamesResult, error) {
	return c.fetchOwnedGames(context.Background(), steamID, webKey, false, cc, false)
}

func (c *Client) GetOwnedGamesForCompare(ctx context.Context, steamID, webKey, cc string) (models.OwnedGamesResult, error) {
	if cached, ok := peekOwnedQuery(steamID); ok {
		go c.silentRefreshOwned(steamID, webKey, true, cc)
		return cached, nil
	}
	return c.fetchOwnedGames(ctx, steamID, webKey, true, cc, false)
}

func (c *Client) GetOwnedGamesLite(steamID, webKey string, includePlayedFree bool) (models.OwnedGamesResult, error) {
	return c.fetchOwnedGames(context.Background(), steamID, webKey, includePlayedFree, "CN", false)
}

func (c *Client) silentRefreshOwned(steamID, webKey string, includePlayedFree bool, cc string) {
	_, _ = c.fetchOwnedGames(context.Background(), steamID, webKey, includePlayedFree, cc, false)
}

func (c *Client) fetchOwnedGames(ctx context.Context, steamID, webKey string, includePlayedFree bool, cc string, enrich bool) (models.OwnedGamesResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.OwnedGamesResult{}, err
	}
	if webKey == "" {
		return models.OwnedGamesResult{}, ErrWebKeyRequired
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return models.OwnedGamesResult{}, err
	}

	params := ownedGamesParams(webKey, steamID, includePlayedFree)
	body, status, err := c.getJSONCtx(ctx, ownedGamesURL, params)
	if err != nil && status == 0 {
		return models.OwnedGamesResult{}, err
	}
	if status == 403 {
		return models.OwnedGamesResult{}, ErrForbidden
	}
	if status == 404 {
		return c.fetchOwnedGamesFallback(ctx, steamID, webKey, includePlayedFree, cc, enrich)
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.OwnedGamesResult{}, err
	}
	return c.parseOwnedGames(steamID, body, cc, enrich)
}

func ownedGamesParams(webKey, steamID string, includePlayedFree bool) url.Values {
	params := url.Values{}
	params.Set("key", webKey)
	params.Set("steamid", steamID)
	params.Set("include_appinfo", "1")
	params.Set("include_extended_appinfo", "1")
	params.Set("format", "json")
	if includePlayedFree {
		params.Set("include_played_free_games", "1")
	}
	return params
}

func (c *Client) fetchOwnedGamesFallback(ctx context.Context, steamID, webKey string, includePlayedFree bool, cc string, enrich bool) (models.OwnedGamesResult, error) {
	params := ownedGamesParams(webKey, steamID, includePlayedFree)
	body, status, err := c.getJSONCtx(ctx, "https://api.steampowered.com/IPlayerService/GetOwnedGames/v1/", params)
	if err != nil && status == 0 {
		return models.OwnedGamesResult{}, err
	}
	if status == 403 {
		return models.OwnedGamesResult{}, ErrForbidden
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.OwnedGamesResult{}, err
	}
	return c.parseOwnedGames(steamID, body, cc, enrich)
}

func (c *Client) parseOwnedGames(steamID string, body []byte, cc string, enrich bool) (models.OwnedGamesResult, error) {
	var parsed ownedGamesResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.OwnedGamesResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	result := models.OwnedGamesResult{}
	appIDs := make([]int, 0, len(parsed.Response.Games))
	for _, g := range parsed.Response.Games {
		result.Games = append(result.Games, models.OwnedGameItem{
			AppID:           g.AppID,
			Name:            g.Name,
			PlaytimeForever: g.PlaytimeForever,
			ImgIconURL:      g.ImgIconURL,
			LastPlayed:      formatUnixTime(g.RtimeLastPlayed),
			RtimeLastPlayed: g.RtimeLastPlayed,
			ParentAppID:     g.ParentAppID,
		})
		appIDs = append(appIDs, g.AppID)
	}
	if len(appIDs) > 0 && enrich {
		c.enrichOwnedGamesPrices(&result, appIDs, cc)
	}
	result.Count = len(result.Games)
	if result.Count == 0 && parsed.Response.GameCount == 0 {
		result.Warning = "游戏库为空，可能是账号游戏库设为私密或确实无游戏"
	}
	persistOwnedQuery(steamID, result)
	return result, nil
}

func (c *Client) enrichOwnedGamesPrices(result *models.OwnedGamesResult, appIDs []int, cc string) {
	details, warn := c.FetchAppDetails(appIDs, cc)
	byID := indexDetails(details)
	for i := range result.Games {
		d, ok := byID[result.Games[i].AppID]
		if !ok {
			continue
		}
		result.Games[i].IsFree = d.IsFree
		result.Games[i].Price = d.Price
		result.Games[i].PriceCents = d.PriceCents
		result.Games[i].Currency = d.Currency
		result.Games[i].DiscountPercent = d.DiscountPercent
		result.Games[i].IsDiscounted = d.IsDiscounted
		result.Games[i].PriceFailed = d.PriceFailed
	}
	result.Warning = joinWarn(result.Warning, warn)
}
