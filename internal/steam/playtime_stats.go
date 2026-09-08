package steam

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"SteamTools/internal/models"
)

func (c *Client) ComparePlaytimeStats(ctx context.Context, steamIDsCSV, webKey string, includeZeroPlaytimeFree bool, onProgress ProgressFunc) (models.PlaytimeStatsResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.PlaytimeStatsResult{}, err
	}
	if webKey == "" {
		return models.PlaytimeStatsResult{}, ErrWebKeyRequired
	}

	result := models.PlaytimeStatsResult{}
	libraries := make(map[string]map[int]models.OwnedGameItem)
	names := make(map[int]string)
	profiles, _ := c.getPlayerSummariesBatch(ids, webKey)
	total := len(ids)

	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.PlaytimeStatsResult{}, err
		}
		emitProgress(onProgress, i+1, total, id, "正在统计游戏时长…")
		summary := models.PlaytimeAccountSummary{SteamID: id}
		if p, ok := profiles[id]; ok {
			summary.PersonaName = p.PersonaName
		}
		owned, err := c.GetOwnedGamesLite(id, webKey, true)
		if err != nil {
			summary.Status = compareStatusFailed
			summary.Message = ownedErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, summary.Message))
			result.Accounts = append(result.Accounts, summary)
			continue
		}
		games := filterGames(owned.Games, includeZeroPlaytimeFree)
		if len(games) == 0 {
			summary.Status = compareStatusExcluded
			summary.Message = "游戏库为空，不参与统计"
			if owned.Warning != "" {
				summary.Message = owned.Warning
			}
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, summary.Message))
			result.Accounts = append(result.Accounts, summary)
			continue
		}

		summary.Status = compareStatusOK
		summary.GameCount = len(games)
		summary.Message = "已纳入统计"
		lib := make(map[int]models.OwnedGameItem, len(games))
		for _, g := range games {
			summary.TotalPlaytime += g.PlaytimeForever
			lib[g.AppID] = g
			if g.Name != "" {
				names[g.AppID] = g.Name
			}
		}
		result.TotalPlaytimeAll += summary.TotalPlaytime
		result.Accounts = append(result.Accounts, summary)
		result.ValidIDs = append(result.ValidIDs, id)
		libraries[id] = lib
	}

	if len(result.ValidIDs) == 0 {
		result.Messages = append(result.Messages, "没有有效账号参与统计")
		return result, nil
	}

	result.TopGames = buildTopPlaytimeGames(result.ValidIDs, libraries, names, 50)
	result.PerGameComparison = buildMultiAccountPlaytime(result.ValidIDs, libraries, names)
	return result, nil
}

func ownedErrMsg(err error) string {
	if errors.Is(err, ErrRateLimited) {
		return "请求过于频繁 (429)，请稍后再试"
	}
	if errors.Is(err, ErrForbidden) {
		return "Web Key 无效或无权访问"
	}
	if errors.Is(err, ErrNetwork) {
		return "网络错误"
	}
	return err.Error()
}

func buildTopPlaytimeGames(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string, limit int) []models.PlaytimeGameRow {
	totals := make(map[int]int)
	for _, id := range validIDs {
		for appID, g := range libraries[id] {
			totals[appID] += g.PlaytimeForever
		}
	}
	appIDs := make([]int, 0, len(totals))
	for appID := range totals {
		appIDs = append(appIDs, appID)
	}
	sort.Slice(appIDs, func(i, j int) bool {
		if totals[appIDs[i]] != totals[appIDs[j]] {
			return totals[appIDs[i]] > totals[appIDs[j]]
		}
		return appIDs[i] < appIDs[j]
	})
	if limit > 0 && len(appIDs) > limit {
		appIDs = appIDs[:limit]
	}
	rows := make([]models.PlaytimeGameRow, 0, len(appIDs))
	for _, appID := range appIDs {
		row := models.PlaytimeGameRow{
			AppID:         appID,
			Name:          pickName(appID, validIDs, libraries, names),
			TotalPlaytime: totals[appID],
		}
		for _, id := range validIDs {
			cell := models.CompareAccountCell{SteamID: id}
			if g, ok := libraries[id][appID]; ok {
				cell.HasGame = true
				cell.PlaytimeForever = g.PlaytimeForever
				cell.LastPlayed = g.LastPlayed
			}
			row.Cells = append(row.Cells, cell)
		}
		rows = append(rows, row)
	}
	return rows
}

func buildMultiAccountPlaytime(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) []models.PlaytimeGameRow {
	seen := make(map[int]int)
	for _, id := range validIDs {
		for appID := range libraries[id] {
			seen[appID]++
		}
	}
	appIDs := make([]int, 0)
	for appID, count := range seen {
		if count >= 2 {
			appIDs = append(appIDs, appID)
		}
	}
	sort.Ints(appIDs)
	rows := make([]models.PlaytimeGameRow, 0, len(appIDs))
	for _, appID := range appIDs {
		total := 0
		row := models.PlaytimeGameRow{AppID: appID, Name: pickName(appID, validIDs, libraries, names)}
		for _, id := range validIDs {
			cell := models.CompareAccountCell{SteamID: id}
			if g, ok := libraries[id][appID]; ok {
				cell.HasGame = true
				cell.PlaytimeForever = g.PlaytimeForever
				cell.LastPlayed = g.LastPlayed
				total += g.PlaytimeForever
			}
			row.Cells = append(row.Cells, cell)
		}
		row.TotalPlaytime = total
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		return rows[i].TotalPlaytime > rows[j].TotalPlaytime
	})
	return rows
}
