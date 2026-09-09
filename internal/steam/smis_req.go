package steam

import (
	"strings"
	"time"

	"SteamTools/internal/models"
)

var smisPlatAll = []string{"buff", "uuyp", "c5", "igxe", "eco"}

func smisNormModel(m int) int {
	if m < 0 || m > 3 {
		return 0
	}
	return m
}

func smisNormPlatforms(in []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 5)
	for _, p := range in {
		p = strings.ToLower(strings.TrimSpace(p))
		if !smisPlatOK(p) || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) == 0 {
		return append([]string{}, smisPlatAll...)
	}
	return out
}

func smisPlatOK(p string) bool {
	switch p {
	case "buff", "uuyp", "c5", "igxe", "eco":
		return true
	}
	return false
}

func smisNormMinutes(n int) int {
	if n < 5 {
		return 120
	}
	if n > 1440 {
		return 1440
	}
	return n
}

func smisTimeAfter(minutes int) string {
	loc := time.FixedZone("CST", 8*3600)
	return time.Now().In(loc).Add(-time.Duration(minutes) * time.Minute).Format("2006-01-02 15:04:05")
}

func smisListBody(q models.SmisExchangeQuery) smisListReq {
	page := pyPage(q.Page)
	appID := strings.TrimSpace(q.AppID)
	var id *string
	if appID == "730" || appID == "570" {
		id = &appID
	}
	minP, maxP := q.MinPrice, q.MaxPrice
	if minP < 0 {
		minP = 0
	}
	if maxP <= 0 {
		maxP = 5000
	}
	if maxP < minP {
		minP, maxP = maxP, minP
	}
	minQty := q.MinQty
	if minQty < 0 {
		minQty = 0
	}
	maxRate := q.MaxRate
	if maxRate <= 0 {
		maxRate = 1.5
	}
	return smisFillTaxes(smisListReq{
		Model: smisNormModel(q.Model), Platforms: smisNormPlatforms(q.Platforms),
		AppID: id, MinPrice: minP, MaxPrice: maxP, MinTransactionQuantity: minQty,
		MinWeekGrowthRate: -0.1, MaxWeekGrowthRate: 0.1,
		MinRate: q.MinRate, MaxRate: maxRate, MinSteamSellSubBuyRatio: 0.3,
		TimeAfter: smisTimeAfter(smisNormMinutes(q.Minutes)),
		PageNum:   page, PageSize: smisPageSize,
	})
}

func smisFillTaxes(r smisListReq) smisListReq {
	r.BuffTax, r.BuffLimit = 0.015, 9999999
	r.UuypTax, r.UuypLimit = 0.01, 9999999
	r.C5Tax, r.C5Limit = 0.01, 100
	r.IgxeTax, r.IgxeLimit = 0.006, 9999999
	r.EcoTax, r.EcoLimit = 0, 9999999
	return r
}
