package steam

import (
	"encoding/json"
	"fmt"
	"net/url"
)

const resolveVanityURL = "https://api.steampowered.com/ISteamUser/ResolveVanityURL/v0001/"

func (c *Client) ResolveVanityURL(webKey, vanityURL string) (string, error) {
	if webKey == "" {
		return "", ErrWebKeyRequired
	}
	if vanityURL == "" {
		return "", ErrInvalidVanityURL
	}

	params := url.Values{}
	params.Set("key", webKey)
	params.Set("vanityurl", vanityURL)

	body, status, err := c.getJSON(resolveVanityURL, params)
	if err != nil && status == 0 {
		return "", err
	}
	if status == 403 {
		return "", ErrForbidden
	}
	if status < 200 || status >= 300 {
		return "", fmt.Errorf("请求失败 (HTTP %d)", status)
	}

	var parsed struct {
		Response struct {
			SteamID string `json:"steamid"`
			Success int    `json:"success"`
		} `json:"response"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("%w: %v", ErrNetwork, err)
	}
	if parsed.Response.Success != 1 {
		return "", ErrInvalidVanityURL
	}
	if err := ValidateSteamID(parsed.Response.SteamID); err != nil {
		return "", ErrInvalidVanityURL
	}
	return parsed.Response.SteamID, nil
}

func (c *Client) ResolveSteamIDInput(webKey, input string) (string, error) {
	if ValidateSteamID(input) == nil {
		return input, nil
	}
	return c.ResolveVanityURL(webKey, input)
}
