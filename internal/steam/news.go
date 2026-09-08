package steam

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"

	"SteamTools/internal/models"
)

const newsURL = "https://api.steampowered.com/ISteamNews/GetNewsForApp/v0002/"

func (c *Client) GetNewsForApp(appID int) (models.NewsResult, error) {
	if appID <= 0 {
		return models.NewsResult{}, fmt.Errorf("AppID 无效")
	}

	params := url.Values{}
	params.Set("appid", fmt.Sprintf("%d", appID))
	params.Set("count", "15")
	params.Set("maxlength", "400")

	body, status, err := c.getJSON(newsURL, params)
	if err != nil && status == 0 {
		return models.NewsResult{}, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return models.NewsResult{}, err
	}

	var parsed struct {
		AppNews struct {
			AppID     int `json:"appid"`
			NewsItems []struct {
				Title    string `json:"title"`
				URL      string `json:"url"`
				Author   string `json:"author"`
				Contents string `json:"contents"`
				Date     int    `json:"date"`
				FeedName string `json:"feedname"`
			} `json:"newsitems"`
		} `json:"appnews"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return models.NewsResult{}, fmt.Errorf("%w: %v", ErrNetwork, err)
	}

	result := models.NewsResult{AppID: appID}
	for _, n := range parsed.AppNews.NewsItems {
		result.Items = append(result.Items, models.NewsItem{
			Title:    n.Title,
			URL:      n.URL,
			Author:   n.Author,
			Summary:  trimHTML(n.Contents),
			Date:     formatUnixTime(n.Date),
			FeedName: n.FeedName,
		})
	}
	result.Count = len(result.Items)
	if result.Count == 0 {
		result.Warning = "暂无新闻公告"
	}
	return result, nil
}

func trimHTML(s string) string {
	return stripNewsText(s, 300)
}

var (
	htmlTagRe    = regexp.MustCompile(`(?s)<[^>]*>`)
	steamTokenRe = regexp.MustCompile(`\{STEAM_[A-Z0-9_]+\}[^\s]*`)
	multiSpaceRe = regexp.MustCompile(`\s+`)
)

func stripNewsText(s string, max int) string {
	s = steamTokenRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "[img]", "")
	s = strings.ReplaceAll(s, "[/img]", "")
	s = htmlTagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
	if max > 0 && len([]rune(s)) > max {
		r := []rune(s)
		return string(r[:max]) + "…"
	}
	return s
}
