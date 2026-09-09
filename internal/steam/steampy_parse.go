package steam

import (
	"encoding/json"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

type pyEnvelope struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Code    int             `json:"code"`
	Result  json.RawMessage `json:"result"`
}

type pyGameRaw struct {
	ID          string    `json:"id"`
	GameName    string    `json:"gameName"`
	OriPrice    float64   `json:"oriPrice"`
	GamePrice   float64   `json:"gamePrice"`
	HisPrice    float64   `json:"hisPrice"`
	KeyPrice    float64   `json:"keyPrice"`
	KeySales    int       `json:"keySales"`
	KeyDiscount float64   `json:"keyDiscount"`
	GameURL     string    `json:"gameUrl"`
	GameAva     string    `json:"gameAva"`
	AppID       string    `json:"appId"`
	SteamApp    *pyAppRaw `json:"steamApp"`
}

type pyAppRaw struct {
	GameName           string `json:"gameName"`
	GameNameEn         string `json:"gameNameEn"`
	AppID              string `json:"appId"`
	Type               string `json:"type"`
	SupportedLanguages string `json:"supportedLanguages"`
	GameAva            string `json:"gameAva"`
}

type pyPageRaw struct {
	Content       []pyGameRaw `json:"content"`
	TotalPages    int         `json:"totalPages"`
	TotalElements int         `json:"totalElements"`
}

type pySaleRaw struct {
	SaleID    string  `json:"saleId"`
	KeyPrice  float64 `json:"keyPrice"`
	Discount  float64 `json:"discount"`
	Stock     int     `json:"stock"`
	Sold      int     `json:"sold"`
	SteamName string  `json:"steamName"`
}

func parsePyEnvelope(body []byte) (pyEnvelope, error) {
	var env pyEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return env, ErrSteamPyUnavailable
	}
	return env, nil
}

func pyEnvelopeErr(env pyEnvelope) error {
	if env.Code == 401 || (!env.Success && env.Code == 401) {
		return ErrSteamPyAuth
	}
	if env.Success && env.Code == 200 {
		return nil
	}
	msg := strings.TrimSpace(env.Message)
	if msg == "" || msg == "success" {
		return ErrSteamPyUnavailable
	}
	return fmtPyMsg(msg)
}

func fmtPyMsg(msg string) error {
	return errString(msg)
}

type errString string

func (e errString) Error() string { return string(e) }

func parsePyGame(raw pyGameRaw) models.SteamPyGameItem {
	it := models.SteamPyGameItem{
		GameID: raw.ID, Name: raw.GameName, Cover: safeHTTPURL(raw.GameAva),
		OriPrice: raw.OriPrice, GamePrice: raw.GamePrice, HisPrice: raw.HisPrice,
		KeyPrice: raw.KeyPrice, KeySales: raw.KeySales, KeyDiscount: raw.KeyDiscount,
		SteamURL: safeSteamStoreURL(raw.GameURL), AppID: atoiSafe(raw.AppID),
	}
	fillPyApp(&it, raw.SteamApp)
	return it
}

func fillPyApp(it *models.SteamPyGameItem, app *pyAppRaw) {
	if app == nil {
		return
	}
	if app.GameName != "" {
		it.Name = app.GameName
	}
	it.NameEn, it.Type, it.Languages = app.GameNameEn, app.Type, app.SupportedLanguages
	if app.GameAva != "" {
		it.Cover = safeHTTPURL(app.GameAva)
	}
	if n := atoiSafe(app.AppID); n > 0 {
		it.AppID = n
	}
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	if n < 0 {
		return 0
	}
	return n
}
