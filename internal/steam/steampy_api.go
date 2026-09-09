package steam

import (
	"encoding/json"
	"net/url"
	"strings"

	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

func (c *Client) GetSteamPyList(page int, query string) (models.SteamPyListResult, error) {
	page = pyPage(page)
	q := clipPyName(query)
	env, err := c.fetchPyList(page, q)
	if err != nil {
		return models.SteamPyListResult{}, err
	}
	return parsePyListResult(env, page, q)
}

func (c *Client) fetchPyList(page int, query string) (pyEnvelope, error) {
	if query == "" {
		return c.pyCall(pyKeyHot, pyListParams(page, 30, "createTime", "desc", ""))
	}
	return c.pyCall(pyByName, pyListParams(page, 30, "keyTx", "asc", query))
}

func parsePyListResult(env pyEnvelope, page int, query string) (models.SteamPyListResult, error) {
	var pageRaw pyPageRaw
	if json.Unmarshal(env.Result, &pageRaw) != nil {
		return models.SteamPyListResult{}, ErrSteamPyUnavailable
	}
	items := make([]models.SteamPyGameItem, 0, len(pageRaw.Content))
	for _, raw := range pageRaw.Content {
		it := parsePyGame(raw)
		if it.GameID == "" {
			continue
		}
		items = append(items, it)
	}
	return models.SteamPyListResult{
		Items: items, Page: page, TotalPages: pageRaw.TotalPages,
		TotalElements: pageRaw.TotalElements, Query: query,
	}, nil
}

func (c *Client) TestSteamPyToken(token string) models.SteamPyTestResult {
	tok := strings.TrimSpace(token)
	if tok == "" {
		saved, err := settings.LoadSteamPyToken()
		if err != nil || saved == "" {
			return models.SteamPyTestResult{OK: false, Message: ErrSteamPyNoToken.Error()}
		}
		tok = saved
	} else {
		norm, err := settings.NormalizeSteamPyToken(tok)
		if err != nil {
			return models.SteamPyTestResult{OK: false, Message: err.Error()}
		}
		tok = norm
	}
	_, err := c.pyCallToken(pyKeyHot, pyListParams(1, 1, "createTime", "desc", ""), tok)
	if err != nil {
		return models.SteamPyTestResult{OK: false, Message: err.Error()}
	}
	return models.SteamPyTestResult{OK: true, Message: "SteamPy token 可用"}
}

func (c *Client) pyCallToken(rawURL string, params url.Values, tok string) (pyEnvelope, error) {
	body, err := c.pyGETToken(rawURL, params, tok)
	if err != nil {
		return pyEnvelope{}, err
	}
	env, err := parsePyEnvelope(body)
	if err != nil {
		return env, err
	}
	return env, pyEnvelopeErr(env)
}

func (c *Client) GetSteamPyDetail(gameID string) (models.SteamPyDetailResult, error) {
	id := safePyGameID(gameID)
	if id == "" {
		return models.SteamPyDetailResult{}, errString("游戏编号无效")
	}
	game, err := c.fetchPyOne(id)
	if err != nil {
		return models.SteamPyDetailResult{}, err
	}
	sales, total, warn := c.fetchPySales(id)
	return models.SteamPyDetailResult{Game: game, Sales: sales, SaleTotal: total, Warning: warn}, nil
}

func (c *Client) fetchPyOne(id string) (models.SteamPyGameItem, error) {
	p := url.Values{}
	p.Set("gameId", id)
	env, err := c.pyCall(pyGetOne, p)
	if err != nil {
		return models.SteamPyGameItem{}, err
	}
	var raw pyGameRaw
	if json.Unmarshal(env.Result, &raw) != nil {
		return models.SteamPyGameItem{}, ErrSteamPyUnavailable
	}
	return parsePyGame(raw), nil
}

func (c *Client) fetchPySales(id string) ([]models.SteamPySaleItem, int, string) {
	p := pyListParams(1, 20, "keyPrice", "asc", "")
	p.Set("gameId", id)
	env, err := c.pyCall(pyListSale, p)
	if err != nil {
		return nil, 0, err.Error()
	}
	return parsePySales(env)
}

func parsePySales(env pyEnvelope) ([]models.SteamPySaleItem, int, string) {
	var page struct {
		Content       []pySaleRaw `json:"content"`
		TotalElements int         `json:"totalElements"`
	}
	if json.Unmarshal(env.Result, &page) != nil {
		return nil, 0, "挂单解析失败"
	}
	out := make([]models.SteamPySaleItem, 0, len(page.Content))
	for _, s := range page.Content {
		out = append(out, models.SteamPySaleItem{
			SaleID: s.SaleID, KeyPrice: s.KeyPrice, Discount: s.Discount,
			Stock: s.Stock, Sold: s.Sold, SteamName: s.SteamName,
		})
	}
	return out, page.TotalElements, ""
}

func (c *Client) MatchSteamPyByApp(appID int, gameName string) (models.SteamPyMatchResult, error) {
	if appID <= 0 {
		return models.SteamPyMatchResult{AppID: appID}, nil
	}
	name := strings.TrimSpace(gameName)
	if name == "" {
		return models.SteamPyMatchResult{AppID: appID}, nil
	}
	env, err := c.pyCall(pyByName, pyListParams(1, 30, "keyTx", "asc", name))
	if err != nil {
		return models.SteamPyMatchResult{AppID: appID}, err
	}
	out, err := parsePyListResult(env, 1, name)
	if err != nil {
		return models.SteamPyMatchResult{AppID: appID}, err
	}
	return pickPyByApp(out.Items, appID), nil
}

func pickPyByApp(items []models.SteamPyGameItem, appID int) models.SteamPyMatchResult {
	for _, it := range items {
		if it.AppID == appID {
			return models.SteamPyMatchResult{AppID: appID, Found: true, Game: it}
		}
	}
	return models.SteamPyMatchResult{AppID: appID, Found: false}
}
