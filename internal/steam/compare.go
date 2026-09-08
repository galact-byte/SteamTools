package steam

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"SteamTools/internal/models"
)

const (
	compareStatusOK       = "ok"
	compareStatusExcluded = "excluded"
	compareStatusFailed   = "failed"

	highlightMinMinutes = 120
	highlightLowMinutes = 60
	compareOwnedWorkers = 3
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

type ownedFetch struct {
	id    string
	owned models.OwnedGamesResult
	err   error
}

func firstCanceled(fetched []ownedFetch) error {
	for _, f := range fetched {
		if isCanceled(f.err) {
			return f.err
		}
	}
	return nil
}

func ownedFailMessage(err error) string {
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

func appendOwnedStatus(result *models.LibraryCompareResult, status models.CompareAccountStatus, st, msg string) {
	status.Status = st
	status.Message = msg
	if st != compareStatusOK {
		result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", status.SteamID, msg))
	}
	result.Accounts = append(result.Accounts, status)
}

func putOwnedLib(libraries map[string]map[int]models.OwnedGameItem, names map[int]string, id string, games []models.OwnedGameItem) {
	lib := make(map[int]models.OwnedGameItem, len(games))
	for _, g := range games {
		lib[g.AppID] = g
		if g.Name != "" {
			names[g.AppID] = g.Name
		}
	}
	libraries[id] = lib
}

func ownedSkipMessage(owned models.OwnedGamesResult, includeZero bool, action string) string {
	if action == "" {
		action = "比对"
	}
	n := len(owned.Games)
	if n > 0 && !includeZero {
		return fmt.Sprintf("该账号有 %d 款游戏，但均为 0 时长，未纳入%s。请勾选「包含未玩过的游戏」", n, action)
	}
	if owned.Warning != "" {
		return owned.Warning
	}
	return "游戏库为空，不参与" + action
}

func applyOwnedFetch(result *models.LibraryCompareResult, libraries map[string]map[int]models.OwnedGameItem, names map[int]string, f ownedFetch, includeZero bool, ccByID map[string]string) {
	status := models.CompareAccountStatus{SteamID: f.id, Region: regionOrCN(ccByID[f.id])}
	if f.err != nil {
		appendOwnedStatus(result, status, compareStatusFailed, ownedFailMessage(f.err))
		return
	}
	games := filterGames(f.owned.Games, includeZero)
	if len(games) == 0 {
		appendOwnedStatus(result, status, compareStatusExcluded, ownedSkipMessage(f.owned, includeZero, "比对"))
		return
	}
	status.GameCount = len(games)
	appendOwnedStatus(result, status, compareStatusOK, "已纳入比对")
	result.ValidIDs = append(result.ValidIDs, f.id)
	putOwnedLib(libraries, names, f.id, games)
}

func foldOwnedFetches(fetched []ownedFetch, includeZero bool, ccByID map[string]string) (models.LibraryCompareResult, map[string]map[int]models.OwnedGameItem, map[int]string) {
	result := models.LibraryCompareResult{}
	libraries := make(map[string]map[int]models.OwnedGameItem)
	names := make(map[int]string)
	for _, f := range fetched {
		applyOwnedFetch(&result, libraries, names, f, includeZero, ccByID)
	}
	return result, libraries, names
}

func finishLibraryCompare(result models.LibraryCompareResult, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) models.LibraryCompareResult {
	if len(result.ValidIDs) < 2 {
		result.Messages = append(result.Messages, "有效参与比对的账号不足 2 个，无法计算交集")
		return result
	}
	result.Intersection = buildIntersection(result.ValidIDs, libraries, names)
	result.Exclusive = buildExclusive(result.ValidIDs, libraries, names)
	result.Union = buildUnion(result.ValidIDs, libraries, names)
	return result
}

func (c *Client) fetchOwnedForCompare(ctx context.Context, ids []string, webKey string, ccByID map[string]string, onProgress ProgressFunc) []ownedFetch {
	n := len(ids)
	out := make([]ownedFetch, n)
	sem := make(chan struct{}, compareOwnedWorkers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	emitProgress(onProgress, 0, n, "", "正在获取游戏库…")
	for i, id := range ids {
		wg.Add(1)
		go c.ownedCompareWorker(ctx, i, id, webKey, ccByID[id], sem, &wg, out, &mu, &done, n, onProgress)
	}
	wg.Wait()
	return out
}

func (c *Client) ownedCompareWorker(ctx context.Context, i int, id, webKey, cc string, sem chan struct{}, wg *sync.WaitGroup, out []ownedFetch, mu *sync.Mutex, done *int, total int, onProgress ProgressFunc) {
	defer wg.Done()
	if err := abortCompare(ctx); err != nil {
		out[i] = ownedFetch{id: id, err: err}
		return
	}
	sem <- struct{}{}
	defer func() { <-sem }()
	owned, err := c.GetOwnedGamesForCompare(ctx, id, webKey, cc)
	out[i] = ownedFetch{id: id, owned: owned, err: err}
	mu.Lock()
	*done++
	cur := *done
	mu.Unlock()
	emitProgress(onProgress, cur, total, id, "已完成游戏库")
}

func (c *Client) CompareGameLibraries(ctx context.Context, steamIDsCSV, webKey string, includeZeroPlaytime bool, ccByID map[string]string, onProgress ProgressFunc) (models.LibraryCompareResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.LibraryCompareResult{}, err
	}
	if webKey == "" {
		return models.LibraryCompareResult{}, ErrWebKeyRequired
	}
	fetched := c.fetchOwnedForCompare(ctx, ids, webKey, ccByID, onProgress)
	if err := firstCanceled(fetched); err != nil {
		return models.LibraryCompareResult{}, err
	}
	result, libraries, names := foldOwnedFetches(fetched, includeZeroPlaytime, ccByID)
	result = finishLibraryCompare(result, libraries, names)
	c.attachLibraryPrices(&result, libraries, ccByID)
	return result, nil
}

func buildIntersection(validIDs []string, libraries map[string]map[int]models.OwnedGameItem, names map[int]string) []models.CompareGameRow {
	if len(validIDs) < 2 {
		return nil
	}
	seen := make(map[int]bool)
	appIDs := make([]int, 0)
	for _, id := range validIDs {
		for appID := range libraries[id] {
			if seen[appID] {
				continue
			}
			seen[appID] = true
			if libraryOwnerCount(appID, validIDs, libraries) >= 2 {
				appIDs = append(appIDs, appID)
			}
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

func libraryOwnerCount(appID int, ids []string, libraries map[string]map[int]models.OwnedGameItem) int {
	n := 0
	for _, id := range ids {
		if _, ok := libraries[id][appID]; ok {
			n++
		}
	}
	return n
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

func (c *Client) attachLibraryPrices(result *models.LibraryCompareResult, libraries map[string]map[int]models.OwnedGameItem, ccByID map[string]string) {
	appIDs := uniqueAppIDsFromLibrary(libraries)
	if len(appIDs) == 0 {
		return
	}
	prices := c.peekPricesByCC(appIDs, ccListOf(result.ValidIDs, ccByID))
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
