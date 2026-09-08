package steam

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"SteamTools/internal/models"
)

const (
	compareStatusOK       = "ok"
	compareStatusExcluded = "excluded"
	compareStatusFailed   = "failed"

	highlightMinMinutes = 120
	highlightLowMinutes = 60
)

func parseSteamIDList(raw string) ([]string, error) {
	raw = strings.ReplaceAll(raw, "\n", ",")
	raw = strings.ReplaceAll(raw, ";", ",")
	parts := strings.Split(raw, ",")
	seen := make(map[string]bool)
	out := make([]string, 0)
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if err := ValidateSteamID(p); err != nil {
			return nil, fmt.Errorf("无效的 SteamID64: %s", p)
		}
		if seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	if len(out) < 2 {
		return nil, errors.New("至少需要 2 个不同的 SteamID64 参与比对")
	}
	return out, nil
}

func filterGames(games []models.OwnedGameItem, includeZeroPlaytime bool) []models.OwnedGameItem {
	if includeZeroPlaytime {
		return games
	}
	out := make([]models.OwnedGameItem, 0, len(games))
	for _, g := range games {
		if g.PlaytimeForever > 0 {
			out = append(out, g)
		}
	}
	return out
}

func (c *Client) CompareGameLibraries(ctx context.Context, steamIDsCSV, webKey string, includeZeroPlaytime bool, ccByID map[string]string, onProgress ProgressFunc) (models.LibraryCompareResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.LibraryCompareResult{}, err
	}
	if webKey == "" {
		return models.LibraryCompareResult{}, ErrWebKeyRequired
	}

	result := models.LibraryCompareResult{}
	libraries := make(map[string]map[int]models.OwnedGameItem)
	names := make(map[int]string)
	total := len(ids)

	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.LibraryCompareResult{}, err
		}
		emitProgress(onProgress, i, total, id, "正在获取游戏库…")
		status := models.CompareAccountStatus{SteamID: id, Region: regionOrCN(ccByID[id])}
		owned, err := c.GetOwnedGamesForCompare(ctx, id, webKey, ccByID[id])
		if err != nil {
			if isCanceled(err) {
				return models.LibraryCompareResult{}, err
			}
			status.Status = compareStatusFailed
			if errors.Is(err, ErrRateLimited) {
				status.Message = "请求过于频繁 (429)，请稍后再试"
			} else if errors.Is(err, ErrForbidden) {
				status.Message = "Web Key 无效或无权访问"
			} else if errors.Is(err, ErrNetwork) {
				status.Message = "网络错误"
			} else {
				status.Message = err.Error()
			}
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			emitProgress(onProgress, i+1, total, id, "已完成游戏库")
			continue
		}
		games := filterGames(owned.Games, includeZeroPlaytime)
		if len(games) == 0 {
			status.Status = compareStatusExcluded
			if owned.Warning != "" {
				status.Message = owned.Warning
			} else {
				status.Message = "游戏库为空，不参与比对"
			}
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			emitProgress(onProgress, i+1, total, id, "已完成游戏库")
			continue
		}

		status.Status = compareStatusOK
		status.GameCount = len(games)
		status.Message = "已纳入比对"
		result.Accounts = append(result.Accounts, status)
		result.ValidIDs = append(result.ValidIDs, id)

		lib := make(map[int]models.OwnedGameItem, len(games))
		for _, g := range games {
			lib[g.AppID] = g
			if g.Name != "" {
				names[g.AppID] = g.Name
			}
		}
		libraries[id] = lib
		emitProgress(onProgress, i+1, total, id, "已完成游戏库")
	}

	if len(result.ValidIDs) < 2 {
		result.Messages = append(result.Messages, "有效参与比对的账号不足 2 个，无法计算交集")
		return result, nil
	}

	result.Intersection = buildIntersection(result.ValidIDs, libraries, names)
	result.Exclusive = buildExclusive(result.ValidIDs, libraries, names)
	result.Union = buildUnion(result.ValidIDs, libraries, names)
	if err := abortCompare(ctx); err != nil {
		return result, err
	}
	c.attachLibraryPrices(ctx, &result, libraries, ccByID, onProgress)
	if err := abortCompare(ctx); err != nil {
		return result, err
	}
	return result, nil
}

func buildIntersection(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) []models.CompareGameRow {
	if len(validIDs) == 0 {
		return nil
	}
	first := libraries[validIDs[0]]
	appIDs := make([]int, 0, len(first))
	for appID := range first {
		if inAllLibraries(appID, validIDs, libraries) {
			appIDs = append(appIDs, appID)
		}
	}
	sort.Ints(appIDs)
	rows := make([]models.CompareGameRow, 0, len(appIDs))
	for _, appID := range appIDs {
		row := buildRow(appID, pickName(appID, validIDs, libraries, names), validIDs, libraries)
		row.Highlight, row.HighlightSteamID, row.HighlightReason = detectPlaytimeHighlight(row.Cells)
		rows = append(rows, row)
	}
	return rows
}

func buildExclusive(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) []models.CompareExclusiveBlock {
	blocks := make([]models.CompareExclusiveBlock, 0, len(validIDs))
	for _, id := range validIDs {
		lib := libraries[id]
		if lib == nil {
			continue
		}
		others := otherIDs(validIDs, id)
		appIDs := make([]int, 0)
		for appID := range lib {
			if !inAnyLibrary(appID, others, libraries) {
				appIDs = append(appIDs, appID)
			}
		}
		sort.Ints(appIDs)
		block := models.CompareExclusiveBlock{SteamID: id}
		for _, appID := range appIDs {
			block.Games = append(block.Games, buildRow(appID, pickName(appID, validIDs, libraries, names), validIDs, libraries))
		}
		if len(block.Games) > 0 {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func buildUnion(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) []models.CompareGameRow {
	seen := make(map[int]bool)
	appIDs := make([]int, 0)
	for _, id := range validIDs {
		for appID := range libraries[id] {
			if !seen[appID] {
				seen[appID] = true
				appIDs = append(appIDs, appID)
			}
		}
	}
	sort.Ints(appIDs)
	rows := make([]models.CompareGameRow, 0, len(appIDs))
	for _, appID := range appIDs {
		row := buildRow(appID, pickName(appID, validIDs, libraries, names), validIDs, libraries)
		if len(row.Cells) > 0 {
			row.Highlight, row.HighlightSteamID, row.HighlightReason = detectPlaytimeHighlight(row.Cells)
		}
		rows = append(rows, row)
	}
	return rows
}

func buildRow(appID int, name string, validIDs []string, libraries map[string]map[int]models.OwnedGameItem) models.CompareGameRow {
	if name == "" {
		name = fmt.Sprintf("AppID %d", appID)
	}
	row := models.CompareGameRow{AppID: appID, Name: name}
	for _, id := range validIDs {
		cell := models.CompareAccountCell{SteamID: id}
		if g, ok := libraries[id][appID]; ok {
			cell.HasGame = true
			cell.PlaytimeForever = g.PlaytimeForever
			cell.LastPlayed = g.LastPlayed
		}
		row.Cells = append(row.Cells, cell)
	}
	return row
}

func detectPlaytimeHighlight(cells []models.CompareAccountCell) (bool, string, string) {
	var maxPT, minPT int = -1, -1
	var maxID string
	active := 0
	for _, c := range cells {
		if !c.HasGame {
			continue
		}
		active++
		if maxPT < 0 || c.PlaytimeForever > maxPT {
			maxPT = c.PlaytimeForever
			maxID = c.SteamID
		}
		if minPT < 0 || c.PlaytimeForever < minPT {
			minPT = c.PlaytimeForever
		}
	}
	if active < 2 || maxPT < highlightMinMinutes {
		return false, "", ""
	}
	if minPT >= highlightLowMinutes {
		return false, "", ""
	}
	if maxPT >= minPT*5 || (maxPT-minPT) >= highlightMinMinutes {
		return true, maxID, fmt.Sprintf("%s 游玩 %d 分钟，其他账号几乎未玩", maxID, maxPT)
	}
	return false, "", ""
}

func inAllLibraries(appID int, ids []string, libraries map[string]map[int]models.OwnedGameItem) bool {
	for _, id := range ids {
		if _, ok := libraries[id][appID]; !ok {
			return false
		}
	}
	return true
}

func inAnyLibrary(appID int, ids []string, libraries map[string]map[int]models.OwnedGameItem) bool {
	for _, id := range ids {
		if _, ok := libraries[id][appID]; ok {
			return true
		}
	}
	return false
}

func otherIDs(all []string, skip string) []string {
	out := make([]string, 0, len(all)-1)
	for _, id := range all {
		if id != skip {
			out = append(out, id)
		}
	}
	return out
}

func pickName(appID int, ids []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) string {
	if n := names[appID]; n != "" {
		return n
	}
	for _, id := range ids {
		if g, ok := libraries[id][appID]; ok && g.Name != "" {
			return g.Name
		}
	}
	return ""
}

func (c *Client) attachLibraryPrices(ctx context.Context, result *models.LibraryCompareResult, libraries map[string]map[int]models.OwnedGameItem, ccByID map[string]string, onProgress ProgressFunc) {
	appIDs := uniqueAppIDsFromLibrary(libraries)
	if len(appIDs) == 0 {
		return
	}
	prices, warn := c.fetchPricesByCC(ctx, appIDs, ccListOf(result.ValidIDs, ccByID), onProgress)
	if warn != "" {
		result.Messages = append(result.Messages, warn)
	}
	fillLibRows(result.Intersection, ccByID, prices)
	fillLibRows(result.Union, ccByID, prices)
	for i := range result.Exclusive {
		fillLibRows(result.Exclusive[i].Games, ccByID, prices)
	}
}

func fillLibRows(rows []models.CompareGameRow, ccByID map[string]string, prices map[string]map[int]models.AppDetailItem) {
	for i := range rows {
		for j := range rows[i].Cells {
			cc := regionOrCN(ccByID[rows[i].Cells[j].SteamID])
			d, ok := lookupCCPrice(prices, cc, rows[i].AppID)
			if !ok {
				continue
			}
			rows[i].Cells[j].Price = d.Price
			rows[i].Cells[j].PriceCents = d.PriceCents
			rows[i].Cells[j].Currency = d.Currency
			rows[i].Cells[j].IsFree = d.IsFree
			rows[i].Cells[j].PriceFailed = d.PriceFailed
		}
	}
}
