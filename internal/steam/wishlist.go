package steam

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"SteamTools/internal/models"
)

const wishlistURL = "https://api.steampowered.com/IWishlistService/GetWishlist/v1/"

type wishlistRawItem struct {
	AppID     int    `json:"appid"`
	Priority  int    `json:"priority"`
	DateAdded int    `json:"date_added"`
	Name      string `json:"name"`
	Title     string `json:"title"`
	AppName   string `json:"app_name"`
}

type wishlistResponse struct {
	Response struct {
		Items []wishlistRawItem `json:"items"`
	} `json:"response"`
}

func (c *Client) GetWishlist(steamID, cc string) (models.WishlistResult, error) {
	return c.fetchWishlist(steamID, cc, false)
}

func (c *Client) GetWishlistWithPrices(steamID, cc string) (models.WishlistResult, error) {
	return c.fetchWishlist(steamID, cc, true)
}

func (c *Client) fetchWishlist(steamID, cc string, withPrices bool) (models.WishlistResult, error) {
	if err := ValidateSteamID(steamID); err != nil {
		return models.WishlistResult{}, err
	}
	params := url.Values{}
	params.Set("steamid", steamID)
	body, status, err := c.getJSON(wishlistURL, params)
	if err != nil && status == 0 {
		return models.WishlistResult{}, err
	}
	if status != 200 {
		return models.WishlistResult{}, fmt.Errorf("%w (HTTP %d)", ErrWishlistUnavailable, status)
	}
	var parsed wishlistResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.WishlistResult{}, fmt.Errorf("%w: %v", ErrWishlistUnavailable, err)
	}
	rawItems := parsed.Response.Items
	result := models.WishlistResult{}
	if len(rawItems) == 0 {
		result.Warning = "愿望单为空或账号愿望单未公开"
		return result, nil
	}

	items := make([]models.WishlistItem, 0, len(rawItems))
	needNames := make([]int, 0)
	for _, raw := range rawItems {
		name := firstRealName(raw.Name, raw.Title, raw.AppName)
		if !isRealAppName(name) {
			name = lookupAppName(raw.AppID)
		}
		item := models.WishlistItem{
			AppID:     raw.AppID,
			Name:      name,
			Priority:  raw.Priority,
			DateAdded: raw.DateAdded,
		}
		if isRealAppName(name) {
			persistAppName(raw.AppID, name)
		} else {
			needNames = append(needNames, raw.AppID)
		}
		items = append(items, item)
	}

	if len(needNames) > 0 {
		details, _ := c.FetchWishlistAppDetails(needNames, cc, nil)
		byID := indexDetails(details)
		for i := range items {
			if isRealAppName(items[i].Name) {
				continue
			}
			if n := realDetailName(byID[items[i].AppID]); isRealAppName(n) {
				items[i].Name = n
				persistAppName(items[i].AppID, n)
			}
		}
	}

	if withPrices {
		appIDs := make([]int, len(items))
		for i, it := range items {
			appIDs[i] = it.AppID
		}
		details, warn := c.FetchWishlistAppDetails(appIDs, cc, nil)
		byID := indexDetails(details)
		for i := range items {
			applyWishlistDetail(&items[i], byID[items[i].AppID])
		}
		result.Warning = warn
	}

	for i := range items {
		if !isRealAppName(items[i].Name) {
			items[i].Name = fmt.Sprintf("AppID %d", items[i].AppID)
		}
	}
	result.Items = items
	result.Count = len(items)
	return result, nil
}

func firstRealName(vals ...string) string {
	for _, v := range vals {
		if isRealAppName(v) {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func realDetailName(d models.AppDetailItem) string {
	if isRealAppName(d.Name) {
		return strings.TrimSpace(d.Name)
	}
	return ""
}

func applyWishlistDetail(item *models.WishlistItem, d models.AppDetailItem) {
	if n := realDetailName(d); isRealAppName(n) {
		item.Name = n
		persistAppName(item.AppID, n)
	}
	item.Price = d.Price
	item.PriceCents = d.PriceCents
	item.Currency = d.Currency
	item.DiscountPercent = d.DiscountPercent
	item.IsDiscounted = d.IsDiscounted
	item.IsFree = d.IsFree
	item.PriceFailed = d.PriceFailed
}
