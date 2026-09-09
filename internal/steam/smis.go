package steam

import (
	"encoding/json"
	"net/http"
	"strconv"

	"SteamTools/internal/models"
)

const (
	smisHost     = "https://smis.club"
	smisExchange = smisHost + "/api/commodity/exchange"
	smisPageSize = 50
)

func (c *Client) GetSmisExchange(q models.SmisExchangeQuery) (models.SmisExchangeResult, error) {
	q.Model = smisNormModel(q.Model)
	q.Page = pyPage(q.Page)
	body, err := json.Marshal(smisListBody(q))
	if err != nil {
		return models.SmisExchangeResult{}, ErrSmisUnavailable
	}
	env, err := c.smisPOST(smisExchange, body)
	if err != nil {
		return models.SmisExchangeResult{}, err
	}
	items := parseSmisRows(env.Data, q.Model)
	return models.SmisExchangeResult{
		Items: items, Page: q.Page, PageSize: smisPageSize,
		LastPage: smisLastPage(len(items)), AppID: q.AppID, Model: q.Model,
	}, nil
}

// smisLastPage is true only when this page is short. A full page (exactly
// pageSize) is treated as "maybe more", not the last page.
func smisLastPage(n int) bool {
	return n < smisPageSize
}

func (c *Client) GetSmisDetail(id, model int) (models.SmisExchangeDetail, error) {
	if id <= 0 {
		return models.SmisExchangeDetail{}, errString("饰品编号无效")
	}
	model = smisNormModel(model)
	env, err := c.smisGET(smisHost + "/api/commodity/" + strconv.Itoa(id))
	if err != nil {
		return models.SmisExchangeDetail{}, err
	}
	row, ok := parseSmisDetailRow(env.Data)
	if !ok {
		return models.SmisExchangeDetail{}, ErrSmisUnavailable
	}
	return smisDetailFromRow(row, model), nil
}

func (c *Client) smisHeaders() (http.Header, error) {
	auth, err := smisAuthHeader()
	if err != nil {
		return nil, ErrSmisAuth
	}
	h := http.Header{}
	h.Set("Auth", auth)
	h.Set("Auth2", smisAuth2)
	h.Set("Origin", smisHost)
	h.Set("Referer", smisHost+"/exchange")
	return h, nil
}

func (c *Client) smisPOST(rawURL string, payload []byte) (smisEnvelope, error) {
	waitBrowseKind("smis")
	h, err := c.smisHeaders()
	if err != nil {
		return smisEnvelope{}, err
	}
	raw, status, err := c.postJSONExtra(nil, rawURL, payload, storeBrowserUA, h)
	return c.smisRead(raw, status, err)
}

func (c *Client) smisGET(rawURL string) (smisEnvelope, error) {
	waitBrowseKind("smis")
	h, err := c.smisHeaders()
	if err != nil {
		return smisEnvelope{}, err
	}
	raw, status, err := c.getJSONExtra(nil, rawURL, nil, storeBrowserUA, true, h)
	return c.smisRead(raw, status, err)
}

func (c *Client) smisRead(raw []byte, status int, err error) (smisEnvelope, error) {
	if status == 401 || status == 403 {
		return smisEnvelope{}, ErrSmisAuth
	}
	if err != nil {
		return smisEnvelope{}, ErrSmisUnavailable
	}
	if e := checkHTTPStatus(status); e != nil {
		return smisEnvelope{}, ErrSmisUnavailable
	}
	return parseSmisEnvelope(raw)
}

type smisListReq struct {
	Model                   int      `json:"model"`
	Platforms               []string `json:"platforms"`
	AppID                   *string  `json:"appid"`
	MinPrice                float64  `json:"minPrice"`
	MaxPrice                float64  `json:"maxPrice"`
	MinTransactionQuantity  int      `json:"minTransactionQuantity"`
	MinWeekGrowthRate       float64  `json:"minWeekGrowthRate"`
	MaxWeekGrowthRate       float64  `json:"maxWeekGrowthRate"`
	MinRate                 float64  `json:"minRate"`
	MaxRate                 float64  `json:"maxRate"`
	MinSteamSellSubBuyRatio float64  `json:"minSteamSellSubBuyRatio"`
	TimeAfter               string   `json:"timeAfter"`
	PageNum                 int      `json:"pageNum"`
	PageSize                int      `json:"pageSize"`
	BuffTax                 float64  `json:"buffTax"`
	BuffLimit               int      `json:"buffLimit"`
	UuypTax                 float64  `json:"uuypTax"`
	UuypLimit               int      `json:"uuypLimit"`
	C5Tax                   float64  `json:"c5Tax"`
	C5Limit                 int      `json:"c5Limit"`
	IgxeTax                 float64  `json:"igxeTax"`
	IgxeLimit               int      `json:"igxeLimit"`
	EcoTax                  float64  `json:"ecoTax"`
	EcoLimit                int      `json:"ecoLimit"`
}
