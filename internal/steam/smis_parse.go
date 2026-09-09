package steam

import (
	"encoding/json"
	"net/url"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

type smisEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

type smisRow struct {
	ID                       int             `json:"id"`
	AppID                    int             `json:"appid"`
	Game                     string          `json:"game"`
	HashName                 string          `json:"hashName"`
	CnName                   string          `json:"cnName"`
	IconURL                  string          `json:"iconUrl"`
	ClassID                  int             `json:"classId"`
	Platform                 string          `json:"platform"`
	ExtremeRatio             float64         `json:"extremeRatio"`
	PriceRatio7              float64         `json:"priceRatio7"`
	SteamSellPrice           float64         `json:"steamSellPrice"`
	SteamBuyPrice            float64         `json:"steamBuyPrice"`
	SteamTransactionQuantity int             `json:"steamTransactionQuantity"`
	BuffID                   int             `json:"buffId"`
	BuffSellPrice            float64         `json:"buffSellPrice"`
	BuffBuyPrice             float64         `json:"buffBuyPrice"`
	UuypID                   int             `json:"uuypId"`
	UuypSellPrice            float64         `json:"uuypSellPrice"`
	UuypBuyPrice             float64         `json:"uuypBuyPrice"`
	C5ID                     json.RawMessage `json:"c5Id"`
	C5SellPrice              float64         `json:"c5SellPrice"`
	C5BuyPrice               float64         `json:"c5BuyPrice"`
	IgxeID                   int             `json:"igxeId"`
	IgxeSellPrice            float64         `json:"igxeSellPrice"`
	IgxeBuyPrice             float64         `json:"igxeBuyPrice"`
	EcoID                    string          `json:"ecoId"`
	EcoSellPrice             float64         `json:"ecoSellPrice"`
	EcoBuyPrice              float64         `json:"ecoBuyPrice"`
	UpdateTime               string          `json:"updateTime"`
	BuffToSteamBySellRatio   float64         `json:"buffToSteamBySellRatio"`
	BuffToSteamByBuyRatio    float64         `json:"buffToSteamByBuyRatio"`
	UuypToSteamBySellRatio   float64         `json:"uuypToSteamBySellRatio"`
	UuypToSteamByBuyRatio    float64         `json:"uuypToSteamByBuyRatio"`
	C5ToSteamBySellRatio     float64         `json:"c5ToSteamBySellRatio"`
	C5ToSteamByBuyRatio      float64         `json:"c5ToSteamByBuyRatio"`
	IgxeToSteamBySellRatio   float64         `json:"igxeToSteamBySellRatio"`
	IgxeToSteamByBuyRatio    float64         `json:"igxeToSteamByBuyRatio"`
	EcoToSteamBySellRatio    float64         `json:"ecoToSteamBySellRatio"`
	EcoToSteamByBuyRatio     float64         `json:"ecoToSteamByBuyRatio"`
	SteamToBuffBySellRatio   float64         `json:"steamToBuffBySellRatio"`
	SteamToBuffByBuyRatio    float64         `json:"steamToBuffByBuyRatio"`
	SteamToUuypBySellRatio   float64         `json:"steamToUuypBySellRatio"`
	SteamToUuypByBuyRatio    float64         `json:"steamToUuypByBuyRatio"`
	SteamToC5BySellRatio     float64         `json:"steamToC5BySellRatio"`
	SteamToC5ByBuyRatio      float64         `json:"steamToC5ByBuyRatio"`
	SteamToIgxeBySellRatio   float64         `json:"steamToIgxeBySellRatio"`
	SteamToIgxeByBuyRatio    float64         `json:"steamToIgxeByBuyRatio"`
	SteamToEcoBySellRatio    float64         `json:"steamToEcoBySellRatio"`
	SteamToEcoByBuyRatio     float64         `json:"steamToEcoByBuyRatio"`
}

func parseSmisEnvelope(body []byte) (smisEnvelope, error) {
	var env smisEnvelope
	if json.Unmarshal(body, &env) != nil {
		return env, ErrSmisUnavailable
	}
	if env.Code == 5000 {
		return env, ErrSmisBadJSON
	}
	if env.Code != 200 {
		return env, ErrSmisUnavailable
	}
	return env, nil
}

func parseSmisRows(raw json.RawMessage, model int) []models.SmisExchangeItem {
	var rows []smisRow
	if json.Unmarshal(raw, &rows) != nil {
		return nil
	}
	out := make([]models.SmisExchangeItem, 0, len(rows))
	for _, r := range rows {
		it := parseSmisRow(r, model)
		if it.ID == 0 && it.HashName == "" {
			continue
		}
		out = append(out, it)
	}
	return out
}

func parseSmisDetailRow(raw json.RawMessage) (smisRow, bool) {
	var row smisRow
	if json.Unmarshal(raw, &row) == nil && (row.ID > 0 || row.HashName != "") {
		return row, true
	}
	var wrap struct {
		Commodity smisRow `json:"commodity"`
		Item      smisRow `json:"item"`
	}
	if json.Unmarshal(raw, &wrap) != nil {
		return smisRow{}, false
	}
	if wrap.Commodity.ID > 0 || wrap.Commodity.HashName != "" {
		return wrap.Commodity, true
	}
	if wrap.Item.ID > 0 || wrap.Item.HashName != "" {
		return wrap.Item, true
	}
	return smisRow{}, false
}

func parseSmisRow(r smisRow, model int) models.SmisExchangeItem {
	plat := strings.ToLower(strings.TrimSpace(r.Platform))
	ratio := smisPickRatio(r, model, plat)
	steam := smisSteamPrice(r, model)
	platPrice := smisPlatPrice(r, plat, model)
	return models.SmisExchangeItem{
		ID: r.ID, AppID: r.AppID, Name: r.CnName, HashName: r.HashName,
		Cover: safeHTTPURL(r.IconURL), Platform: plat,
		Ratio: ratio, SteamPrice: steam, PlatPrice: platPrice,
		NetPrice: smisNetPrice(platPrice, steam, ratio, model),
		WeekChange: r.PriceRatio7,
		SteamQty: r.SteamTransactionQuantity, Updated: r.UpdateTime,
		SteamURL: smisSteamURL(r.AppID, r.HashName), PlatURL: smisPlatURL(r, plat),
		Quotes: smisQuotes(r),
	}
}

func smisNetPrice(plat, steam, ratio float64, model int) float64 {
	if ratio <= 0 {
		return 0
	}
	if model <= 1 {
		if plat > 0 {
			return plat / ratio
		}
		return 0
	}
	if steam > 0 {
		return steam * ratio
	}
	return 0
}

func smisDetailFromRow(r smisRow, model int) models.SmisExchangeDetail {
	return models.SmisExchangeDetail{
		Item: parseSmisRow(r, model), SteamSell: r.SteamSellPrice, SteamBuy: r.SteamBuyPrice,
	}
}

func smisSteamPrice(r smisRow, model int) float64 {
	if model == 1 {
		return r.SteamBuyPrice
	}
	return r.SteamSellPrice
}

func smisPlatPrice(r smisRow, plat string, model int) float64 {
	if model == 3 {
		return smisPlatBuy(r, plat)
	}
	return smisPlatSell(r, plat)
}

func smisPickRatio(r smisRow, model int, plat string) float64 {
	switch model {
	case 1:
		if v := smisToSteam(r, plat, true); v > 0 {
			return v
		}
	case 2:
		return smisSteamTo(r, plat, false)
	case 3:
		return smisSteamTo(r, plat, true)
	}
	if r.ExtremeRatio > 0 {
		return r.ExtremeRatio
	}
	return smisToSteam(r, plat, false)
}

func smisPlatSell(r smisRow, plat string) float64 {
	switch plat {
	case "buff":
		return r.BuffSellPrice
	case "uuyp":
		return r.UuypSellPrice
	case "c5":
		return r.C5SellPrice
	case "igxe":
		return r.IgxeSellPrice
	case "eco":
		return r.EcoSellPrice
	}
	return 0
}

func smisPlatBuy(r smisRow, plat string) float64 {
	switch plat {
	case "buff":
		return r.BuffBuyPrice
	case "uuyp":
		return r.UuypBuyPrice
	case "c5":
		return r.C5BuyPrice
	case "igxe":
		return r.IgxeBuyPrice
	case "eco":
		return r.EcoBuyPrice
	}
	return 0
}

func smisToSteam(r smisRow, plat string, buy bool) float64 {
	switch plat {
	case "buff":
		if buy {
			return r.BuffToSteamByBuyRatio
		}
		return r.BuffToSteamBySellRatio
	case "uuyp":
		if buy {
			return r.UuypToSteamByBuyRatio
		}
		return r.UuypToSteamBySellRatio
	case "c5":
		if buy {
			return r.C5ToSteamByBuyRatio
		}
		return r.C5ToSteamBySellRatio
	case "igxe":
		if buy {
			return r.IgxeToSteamByBuyRatio
		}
		return r.IgxeToSteamBySellRatio
	case "eco":
		if buy {
			return r.EcoToSteamByBuyRatio
		}
		return r.EcoToSteamBySellRatio
	}
	return 0
}

func smisSteamTo(r smisRow, plat string, buy bool) float64 {
	switch plat {
	case "buff":
		if buy {
			return r.SteamToBuffByBuyRatio
		}
		return r.SteamToBuffBySellRatio
	case "uuyp":
		if buy {
			return r.SteamToUuypByBuyRatio
		}
		return r.SteamToUuypBySellRatio
	case "c5":
		if buy {
			return r.SteamToC5ByBuyRatio
		}
		return r.SteamToC5BySellRatio
	case "igxe":
		if buy {
			return r.SteamToIgxeByBuyRatio
		}
		return r.SteamToIgxeBySellRatio
	case "eco":
		if buy {
			return r.SteamToEcoByBuyRatio
		}
		return r.SteamToEcoBySellRatio
	}
	return 0
}

func smisQuotes(r smisRow) []models.SmisPlatQuote {
	out := make([]models.SmisPlatQuote, 0, 5)
	for _, p := range smisPlatAll {
		q := models.SmisPlatQuote{
			Platform: p, SellPrice: smisPlatSell(r, p), BuyPrice: smisPlatBuy(r, p),
			ToSteamSell: smisToSteam(r, p, false), ToSteamBuy: smisToSteam(r, p, true),
			SteamToSell: smisSteamTo(r, p, false), SteamToBuy: smisSteamTo(r, p, true),
			URL: smisPlatURL(r, p),
		}
		if q.SellPrice == 0 && q.BuyPrice == 0 && q.URL == "" {
			continue
		}
		out = append(out, q)
	}
	return out
}

func smisSteamURL(appID int, hash string) string {
	if appID != 730 && appID != 570 {
		return ""
	}
	hash = strings.TrimSpace(hash)
	if hash == "" {
		return ""
	}
	return safeHTTPURL("https://steamcommunity.com/market/listings/" + strconv.Itoa(appID) + "/" + url.PathEscape(hash))
}

func smisPlatURL(r smisRow, plat string) string {
	switch plat {
	case "buff":
		if r.BuffID <= 0 {
			return ""
		}
		return safeHTTPURL("https://buff.163.com/goods/" + strconv.Itoa(r.BuffID))
	case "uuyp":
		return smisUuypURL(r)
	case "c5":
		return smisC5URL(r)
	case "igxe":
		return smisIgxeURL(r)
	case "eco":
		return smisEcoURL(r)
	}
	return ""
}

func smisUuypURL(r smisRow) string {
	if r.UuypID <= 0 || (r.AppID != 730 && r.AppID != 570) {
		return ""
	}
	return safeHTTPURL("https://www.youpin898.com/market/goods-list?listType=10&gameId=" + strconv.Itoa(r.AppID) + "&templateId=" + strconv.Itoa(r.UuypID))
}

func smisC5URL(r smisRow) string {
	id := rawJSONString(r.C5ID)
	game := strings.TrimSpace(r.Game)
	if id == "" || game == "" {
		return ""
	}
	name := url.PathEscape(strings.TrimSpace(r.CnName))
	return safeHTTPURL("https://www.c5game.com/" + url.PathEscape(game) + "/" + url.PathEscape(id) + "/" + name + "/sell")
}

func smisIgxeURL(r smisRow) string {
	if r.IgxeID <= 0 || (r.AppID != 730 && r.AppID != 570) {
		return ""
	}
	return safeHTTPURL("https://www.igxe.cn/product/" + strconv.Itoa(r.AppID) + "/" + strconv.Itoa(r.IgxeID))
}

func smisEcoURL(r smisRow) string {
	if r.AppID == 570 {
		q := url.QueryEscape(strings.TrimSpace(r.CnName))
		if q == "" {
			return ""
		}
		return safeHTTPURL("https://www.ecosteam.cn/market/570-1.html?k=" + q)
	}
	if r.AppID != 730 || r.ClassID <= 0 {
		return ""
	}
	return safeHTTPURL("https://www.ecosteam.cn/goods/" + strconv.Itoa(r.AppID) + "-" + strconv.Itoa(r.ClassID) + "-1-laypageSale-0-1.html")
}

func rawJSONString(raw json.RawMessage) string {
	s := strings.TrimSpace(string(raw))
	if s == "" || s == "null" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		var out string
		if json.Unmarshal(raw, &out) == nil {
			return strings.TrimSpace(out)
		}
	}
	return strings.Trim(s, `"`)
}
