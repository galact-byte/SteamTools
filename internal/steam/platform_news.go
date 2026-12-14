package steam

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

const (
	steamPlatformAppID = 593110
	newsCacheTTL       = 30 * time.Minute
	maxPlatformNews    = 50
	partnerEventsURL   = "https://store.steampowered.com/events/ajaxgetpartnereventspageable/"
	steamNewsRSSURL    = "https://store.steampowered.com/feeds/news/collection/steam"
	steamNewsXMLURL    = "https://store.steampowered.com/feeds/news.xml"
)

var newsFileMu sync.Mutex

type newsCacheFile struct {
	Version int               `json:"version"`
	At      string            `json:"at"`
	Result  models.NewsResult `json:"result"`
}

type newsDraft struct {
	unix int64
	item models.NewsItem
}

func newsCachePath() string {
	return filepath.Join(settings.ConfigDir(), "steam_news.json")
}

func (c *Client) PeekSteamNews() models.NewsResult {
	cached, at, ok := loadNewsCacheAny()
	if !ok {
		return models.NewsResult{}
	}
	cached.FromCache = true
	cached.CacheExpired = time.Since(at) > newsCacheTTL
	cached.CachedAt = at.UTC().Format(time.RFC3339)
	return cached
}

func (c *Client) GetSteamNews() (models.NewsResult, error) {
	result, err := c.fetchSteamNews()
	if err != nil {
		return models.NewsResult{}, ErrNewsUnavailable
	}
	result.FromCache = false
	result.CacheExpired = false
	saveNewsCache(result)
	return result, nil
}

func (c *Client) fetchSteamNews() (models.NewsResult, error) {
	drafts := make([]newsDraft, 0, maxPlatformNews)
	seen := map[string]bool{}
	add := func(list []newsDraft) {
		for _, d := range list {
			key := newsDedupeKey(d.item)
			if key == "" || seen[key] {
				continue
			}
			seen[key] = true
			drafts = append(drafts, d)
		}
	}

	events, evErr := c.fetchPartnerEventsNews()
	add(events)
	rss, rssErr := c.fetchSteamNewsRSS()
	add(rss)
	if len(drafts) < 10 {
		apiItems, _ := c.fetchSteamAppNews(steamPlatformAppID)
		add(apiItems)
	}

	if len(drafts) == 0 {
		return models.NewsResult{}, ErrNewsUnavailable
	}

	sort.Slice(drafts, func(i, j int) bool { return drafts[i].unix > drafts[j].unix })
	if len(drafts) > maxPlatformNews {
		drafts = drafts[:maxPlatformNews]
	}
	items := make([]models.NewsItem, 0, len(drafts))
	for _, d := range drafts {
		items = append(items, d.item)
	}
	result := models.NewsResult{
		Items:    items,
		Count:    len(items),
		CachedAt: time.Now().UTC().Format(time.RFC3339),
	}
	var failed []string
	if evErr != nil {
		failed = append(failed, "商店活动")
	}
	if rssErr != nil {
		failed = append(failed, "新闻RSS")
	}
	if len(failed) > 0 && len(items) > 0 {
		result.Warning = "部分新闻源获取失败：" + strings.Join(failed, "、") + "。已展示可用数据。"
	}
	return result, nil
}

var newsCapsuleFile = regexp.MustCompile(`^[a-fA-F0-9]{40}\.(jpg|jpeg|png|webp)$`)

func partnerNewsImage(clanID, data string) string {
	clan, err := strconv.ParseUint(clanID, 10, 64)
	var media struct {
		Images []string `json:"localized_capsule_image"`
	}
	if err != nil || uint32(clan) == 0 || json.Unmarshal([]byte(data), &media) != nil {
		return ""
	}
	// Steam 的简中与默认语言槽位；图片目录使用社群 ID 的低 32 位。
	for _, i := range []int{6, 0} {
		if i < len(media.Images) && newsCapsuleFile.MatchString(media.Images[i]) {
			return fmt.Sprintf("https://clan.fastly.steamstatic.com/images/%d/%s", uint32(clan), media.Images[i])
		}
	}
	return ""
}

func (c *Client) fetchPartnerEventsNews() ([]newsDraft, error) {
	params := url.Values{}
	params.Set("appid", strconv.Itoa(steamPlatformAppID))
	params.Set("offset", "0")
	params.Set("count", strconv.Itoa(maxPlatformNews))
	params.Set("l", "schinese")
	params.Set("origin", "store")
	body, status, err := c.getJSONWithUA(partnerEventsURL, params, storeBrowserUA, true)
	if err != nil && status == 0 {
		return nil, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, err
	}
	var parsed struct {
		Success int `json:"success"`
		Events  []struct {
			ClanID string          `json:"clan_steamid"`
			Media  string          `json:"jsondata"`
			GID    json.RawMessage `json:"gid"`
			AppID  int             `json:"appid"`
			Name   string          `json:"event_name"`
			RTime  int             `json:"rtime32_start_time"`
			Body   struct {
				Headline string `json:"headline"`
				Body     string `json:"body"`
				PostTime int    `json:"posttime"`
			} `json:"announcement_body"`
		} `json:"events"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	out := make([]newsDraft, 0, len(parsed.Events))
	for _, ev := range parsed.Events {
		title := strings.TrimSpace(ev.Body.Headline)
		if title == "" {
			title = strings.TrimSpace(ev.Name)
		}
		if title == "" {
			continue
		}
		ts := ev.Body.PostTime
		if ts <= 0 {
			ts = ev.RTime
		}
		gid := parseFlexibleGID(ev.GID)
		link := "https://store.steampowered.com/news/app/" + strconv.Itoa(steamPlatformAppID)
		if gid != "" {
			link = fmt.Sprintf("https://store.steampowered.com/news/app/%d/view/%s", steamPlatformAppID, gid)
		}
		out = append(out, newsDraft{
			unix: int64(ts),
			item: models.NewsItem{
				Title:    title,
				URL:      link,
				Author:   "Steam",
				Summary:  stripNewsText(ev.Body.Body, 220),
				Image:    partnerNewsImage(ev.ClanID, ev.Media),
				Date:     formatUnixTime(ts),
				FeedName: "Steam平台",
			},
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty")
	}
	return out, nil
}

func parseFlexibleGID(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return n.String()
	}
	return strings.Trim(string(raw), `"`)
}

func (c *Client) fetchSteamNewsRSS() ([]newsDraft, error) {
	params := url.Values{}
	params.Set("l", "schinese")
	body, status, err := c.getBody(steamNewsRSSURL, params, storeBrowserUA, "application/rss+xml, application/xml, text/xml, */*")
	if err != nil && status == 0 {
		return nil, err
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, err
	}
	items, parseErr := parseRSSNews(body, "Steam平台")
	if parseErr != nil || len(items) == 0 {
		body2, status2, err2 := c.getBody(steamNewsXMLURL, params, storeBrowserUA, "application/rss+xml, application/xml, text/xml, */*")
		if err2 != nil && status2 == 0 {
			if parseErr != nil {
				return nil, parseErr
			}
			return nil, err2
		}
		if err := checkHTTPStatus(status2); err != nil {
			if parseErr != nil {
				return nil, parseErr
			}
			return nil, err
		}
		return parseRSSNews(body2, "Steam新闻")
	}
	return items, nil
}

type rssFeed struct {
	Channel struct {
		Title string    `xml:"title"`
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title   string `xml:"title"`
	Link    string `xml:"link"`
	Desc    string `xml:"description"`
	PubDate string `xml:"pubDate"`
	Author  string `xml:"author"`
	Creator string `xml:"http://purl.org/dc/elements/1.1/ creator"`
	Source  string `xml:"source"`
}

func parseRSSNews(body []byte, defaultSource string) ([]newsDraft, error) {
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	source := strings.TrimSpace(feed.Channel.Title)
	if source == "" {
		source = defaultSource
	}
	out := make([]newsDraft, 0, len(feed.Channel.Items))
	for _, it := range feed.Channel.Items {
		title := strings.TrimSpace(html.UnescapeString(it.Title))
		link := strings.TrimSpace(it.Link)
		if title == "" || link == "" {
			continue
		}
		author := strings.TrimSpace(it.Author)
		if author == "" {
			author = strings.TrimSpace(it.Creator)
		}
		src := strings.TrimSpace(it.Source)
		if src == "" {
			src = source
		}
		ts := parseRSSTime(it.PubDate)
		out = append(out, newsDraft{
			unix: ts,
			item: models.NewsItem{
				Title:    title,
				URL:      link,
				Author:   author,
				Summary:  stripNewsText(it.Desc, 220),
				Date:     formatUnixTime(int(ts)),
				FeedName: src,
			},
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("empty")
	}
	return out, nil
}

func parseRSSTime(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	layouts := []string{
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		"Mon, 02 Jan 2006 15:04:05 MST",
		time.RFC3339,
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Unix()
		}
	}
	return 0
}

func (c *Client) fetchSteamAppNews(appID int) ([]newsDraft, error) {
	res, err := c.GetNewsForApp(appID)
	if err != nil {
		return nil, err
	}
	out := make([]newsDraft, 0, len(res.Items))
	for _, it := range res.Items {
		src := strings.TrimSpace(it.FeedName)
		if src == "" {
			src = "Steam"
		}
		item := it
		item.FeedName = src
		out = append(out, newsDraft{unix: parseNewsDateUnix(it.Date), item: item})
	}
	return out, nil
}

func parseNewsDateUnix(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
	if err != nil {
		return 0
	}
	return t.Unix()
}

func newsDedupeKey(item models.NewsItem) string {
	u := strings.ToLower(strings.TrimSpace(item.URL))
	if u != "" {
		return "u:" + u
	}
	t := strings.ToLower(strings.TrimSpace(item.Title))
	if t == "" {
		return ""
	}
	return "t:" + t
}

func loadNewsCacheAny() (models.NewsResult, time.Time, bool) {
	newsFileMu.Lock()
	defer newsFileMu.Unlock()
	raw, err := os.ReadFile(newsCachePath())
	if err != nil {
		return models.NewsResult{}, time.Time{}, false
	}
	var d newsCacheFile
	if json.Unmarshal(raw, &d) != nil || d.At == "" || len(d.Result.Items) == 0 {
		return models.NewsResult{}, time.Time{}, false
	}
	at, err := time.Parse(time.RFC3339, d.At)
	if err != nil {
		return models.NewsResult{}, time.Time{}, false
	}
	d.Result.CachedAt = d.At
	return d.Result, at, true
}

func saveNewsCache(result models.NewsResult) {
	newsFileMu.Lock()
	defer newsFileMu.Unlock()
	dir := settings.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	at := result.CachedAt
	if at == "" {
		at = time.Now().UTC().Format(time.RFC3339)
		result.CachedAt = at
	}
	result.FromCache = false
	d := newsCacheFile{Version: 1, At: at, Result: result}
	raw, err := json.Marshal(d)
	if err != nil {
		return
	}
	_ = os.WriteFile(newsCachePath(), raw, 0o600)
}
