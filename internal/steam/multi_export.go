package steam

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

func csvPrice(failed bool, price string) string {
	if failed {
		return ""
	}
	return price
}

func sanitizeWishlistCompareNames(result models.WishlistCompareResult) models.WishlistCompareResult {
	fix := func(rows []models.WishlistCompareRow) {
		for i := range rows {
			rows[i].Name = exportAppName(rows[i].AppID, rows[i].Name)
		}
	}
	fix(result.Intersection)
	fix(result.Union)
	for i := range result.Exclusive {
		fix(result.Exclusive[i].Items)
	}
	return result
}

func WishlistCompareToJSON(result models.WishlistCompareResult) (string, error) {
	result = sanitizeWishlistCompareNames(result)
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func WishlistCompareToCSV(result models.WishlistCompareResult) (string, error) {
	if len(result.ValidIDs) == 0 {
		return "", fmt.Errorf("无比对数据可导出")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := []string{"section", "appId", "name", "price", "discountPercent", "isDiscounted"}
	caps := captionsFromCompareAccounts(result.Accounts)
	for _, id := range result.ValidIDs {
		p := captionOf(caps, id)
		header = append(header, p+"_in_wishlist", p+"_priority", p+"_price")
	}
	if err := w.Write(header); err != nil {
		return "", err
	}
	writeWishlistRows := func(section string, rows []models.WishlistCompareRow) error {
		for _, row := range rows {
			rec := []string{
				section,
				strconv.Itoa(row.AppID),
				exportAppName(row.AppID, row.Name),
				row.Price,
				strconv.Itoa(row.DiscountPercent),
				boolStr(row.IsDiscounted),
			}
			cellMap := make(map[string]models.WishlistAccountCell)
			for _, c := range row.Cells {
				cellMap[c.SteamID] = c
			}
			for _, id := range result.ValidIDs {
				c := cellMap[id]
				price := csvPrice(c.PriceFailed, c.Price)
				if c.HasGame {
					rec = append(rec, "是", strconv.Itoa(c.Priority), price)
				} else {
					rec = append(rec, "否", "-", price)
				}
			}
			if err := w.Write(rec); err != nil {
				return err
			}
		}
		return nil
	}
	if err := writeWishlistRows("intersection", result.Intersection); err != nil {
		return "", err
	}
	for _, block := range result.Exclusive {
		if err := writeWishlistRows("exclusive_"+captionOf(caps, block.SteamID), block.Items); err != nil {
			return "", err
		}
	}
	if err := writeWishlistRows("union", result.Union); err != nil {
		return "", err
	}
	w.Flush()
	return buf.String(), w.Error()
}

func PlaytimeStatsToJSON(result models.PlaytimeStatsResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func PlaytimeStatsToCSV(result models.PlaytimeStatsResult) (string, error) {
	if len(result.ValidIDs) == 0 {
		return "", fmt.Errorf("无统计数据可导出")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"section", "steamId", "label", "personaName", "gameCount", "totalPlaytimeMin"}); err != nil {
		return "", err
	}
	ptCaps := map[string]string{}
	for _, acc := range result.Accounts {
		ptCaps[acc.SteamID] = formatExportCaption(acc.Label, acc.SteamID)
		if acc.Status != compareStatusOK {
			continue
		}
		if err := w.Write([]string{
			"account_summary",
			acc.SteamID,
			acc.Label,
			acc.PersonaName,
			strconv.Itoa(acc.GameCount),
			strconv.Itoa(acc.TotalPlaytime),
		}); err != nil {
			return "", err
		}
	}
	header := []string{"section", "appId", "name", "totalPlaytimeMin"}
	for _, id := range result.ValidIDs {
		header = append(header, captionOf(ptCaps, id)+"_playtime_min")
	}
	if err := w.Write(header); err != nil {
		return "", err
	}
	writePT := func(section string, rows []models.PlaytimeGameRow) error {
		for _, row := range rows {
			rec := []string{section, strconv.Itoa(row.AppID), row.Name, strconv.Itoa(row.TotalPlaytime)}
			cellMap := make(map[string]models.CompareAccountCell)
			for _, c := range row.Cells {
				cellMap[c.SteamID] = c
			}
			for _, id := range result.ValidIDs {
				c := cellMap[id]
				if c.HasGame {
					rec = append(rec, strconv.Itoa(c.PlaytimeForever))
				} else {
					rec = append(rec, "-")
				}
			}
			if err := w.Write(rec); err != nil {
				return err
			}
		}
		return nil
	}
	if err := writePT("top_games", result.TopGames); err != nil {
		return "", err
	}
	if err := writePT("cross_account", result.PerGameComparison); err != nil {
		return "", err
	}
	w.Flush()
	return buf.String(), w.Error()
}

func OwnedGamesToJSON(result models.OwnedGamesResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func OwnedGamesToCSV(result models.OwnedGamesResult) (string, error) {
	if len(result.Games) == 0 {
		return "", fmt.Errorf("无游戏数据可导出")
	}
	header := []string{"appId", "name", "playtimeMin", "lastPlayed", "parentAppId", "isFree", "isDLC"}
	if result.IncludeStore || result.IncludeReviews || result.Region != "" {
		header = append(header, "region")
	}
	if result.IncludeStore {
		header = append(header, "price", "initialPrice", "discountPercent", "currency", "storeCachedAt")
	}
	if result.IncludeReviews {
		header = append(header, "totalReviews", "positivePercent", "totalPositive", "totalNegative", "reviewCachedAt")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write(header); err != nil {
		return "", err
	}
	region := result.Region
	for _, g := range result.Games {
		rowRegion := g.Region
		if rowRegion == "" {
			rowRegion = region
		}
		row := []string{
			strconv.Itoa(g.AppID),
			g.Name,
			strconv.Itoa(g.PlaytimeForever),
			g.LastPlayed,
			strconv.Itoa(g.ParentAppID),
			boolStr(g.IsFree),
			boolStr(g.ParentAppID > 0),
		}
		if result.IncludeStore || result.IncludeReviews || result.Region != "" {
			row = append(row, rowRegion)
		}
		if result.IncludeStore {
			row = append(row,
				csvPrice(g.PriceFailed, g.Price),
				g.InitialPrice,
				strconv.Itoa(g.DiscountPercent),
				g.Currency,
				g.StoreCachedAt,
			)
		}
		if result.IncludeReviews {
			row = append(row,
				strconv.Itoa(g.TotalReviews),
				g.PositivePercent,
				strconv.Itoa(g.TotalPositive),
				strconv.Itoa(g.TotalNegative),
				g.ReviewCachedAt,
			)
		}
		if err := w.Write(row); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}

func AchievementCompareToJSON(result models.AchievementCompareResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func AccountInspectToJSON(result models.AccountInspectResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func AccountInspectToCSV(result models.AccountInspectResult) (string, error) {
	if len(result.Rows) == 0 {
		return "", fmt.Errorf("无数据可导出")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{
		"steamId", "label", "personaName", "playerLevel", "gameCount",
		"vacBanned", "vacBanCount", "gameBanCount", "timeCreated", "isPublic", "status", "message",
	}); err != nil {
		return "", err
	}
	for _, row := range result.Rows {
		if err := w.Write([]string{
			row.SteamID,
			row.Label,
			row.PersonaName,
			strconv.Itoa(row.PlayerLevel),
			strconv.Itoa(row.GameCount),
			boolStr(row.VACBanned),
			strconv.Itoa(row.NumberOfVACBans),
			strconv.Itoa(row.NumberOfGameBans),
			row.TimeCreated,
			boolStr(row.IsPublic),
			row.Status,
			row.Message,
		}); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}

func FriendsCompareToJSON(result models.FriendsCompareResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func boolStr(v bool) string {
	if v {
		return "是"
	}
	return "否"
}

func WishlistToJSON(result models.WishlistResult) (string, error) {
	for i := range result.Items {
		result.Items[i].Name = exportAppName(result.Items[i].AppID, result.Items[i].Name)
	}
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func WishlistToCSV(result models.WishlistResult) (string, error) {
	if len(result.Items) == 0 {
		return "", fmt.Errorf("无愿望单数据可导出")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if err := w.Write([]string{"appId", "name", "priority", "dateAdded", "price", "currency", "discountPercent"}); err != nil {
		return "", err
	}
	for _, item := range result.Items {
		if err := w.Write([]string{
			strconv.Itoa(item.AppID),
			exportAppName(item.AppID, item.Name),
			strconv.Itoa(item.Priority),
			strconv.Itoa(item.DateAdded),
			csvPrice(item.PriceFailed, item.Price),
			item.Currency,
			strconv.Itoa(item.DiscountPercent),
		}); err != nil {
			return "", err
		}
	}
	w.Flush()
	return buf.String(), w.Error()
}

func ExportSummaryLines(sections map[string]int) string {
	parts := make([]string, 0, len(sections))
	for k, v := range sections {
		parts = append(parts, fmt.Sprintf("%s %d", k, v))
	}
	return strings.Join(parts, " · ")
}
