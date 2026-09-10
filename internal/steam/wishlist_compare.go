package steam

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"SteamTools/internal/models"
)

func (c *Client) CompareWishlists(ctx context.Context, steamIDsCSV string, ccByID map[string]string, onProgress ProgressFunc) (models.WishlistCompareResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.WishlistCompareResult{}, err
	}

	result := models.WishlistCompareResult{}
	libraries := make(map[string]map[int]models.WishlistItem)
	names := make(map[int]string)
	allAppIDs := make(map[int]bool)
	total := len(ids)
	emitProgress(onProgress, 0, total, "", "正在获取愿望单…")

	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.WishlistCompareResult{}, err
		}
		status := models.CompareAccountStatus{SteamID: id, Region: regionOrCN(ccByID[id])}
		wl, err := c.GetWishlistForCompare(ctx, id, ccByID[id])
		if err != nil {
			if isCanceled(err) {
				return models.WishlistCompareResult{}, err
			}
			status.Status = compareStatusFailed
			status.Message = wishlistErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			emitProgress(onProgress, i+1, total, id, "已完成愿望单")
			continue
		}
		if len(wl.Items) == 0 {
			status.Status = compareStatusExcluded
			if wl.Warning != "" {
				status.Message = wl.Warning
			} else {
				status.Message = "愿望单为空或未公开"
			}
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			emitProgress(onProgress, i+1, total, id, "已完成愿望单")
			continue
		}

		status.Status = compareStatusOK
		status.GameCount = len(wl.Items)
		status.Message = "已纳入比对"
		result.Accounts = append(result.Accounts, status)
		result.ValidIDs = append(result.ValidIDs, id)

		lib := make(map[int]models.WishlistItem, len(wl.Items))
		for _, item := range wl.Items {
			lib[item.AppID] = item
			allAppIDs[item.AppID] = true
			if item.Name != "" && isRealAppName(item.Name) {
				names[item.AppID] = item.Name
			}
		}
		libraries[id] = lib
		emitProgress(onProgress, i+1, total, id, "已完成愿望单")
	}

	if len(result.ValidIDs) < 2 {
		result.Messages = append(result.Messages, "有效参与比对的账号不足 2 个")
		return result, nil
	}

	if err := abortCompare(ctx); err != nil {
		return models.WishlistCompareResult{}, err
	}
	priceMap, warn := c.ensureWishlistComparePrices(ctx, allAppIDs, result.ValidIDs, ccByID, onProgress)
	if err := abortCompare(ctx); err != nil {
		return models.WishlistCompareResult{}, err
	}
	if warn != "" {
		result.Messages = append(result.Messages, warn)
	}
	result.Intersection = buildWishlistIntersection(result.ValidIDs, libraries, names, priceMap, ccByID)
	result.Exclusive = buildWishlistExclusive(result.ValidIDs, libraries, names, priceMap, ccByID)
	result.Union = buildWishlistUnion(result.ValidIDs, libraries, names, priceMap, ccByID)
	return result, nil
}

func wishlistErrMsg(err error) string {
	if errors.Is(err, ErrRateLimited) {
		return "请求过于频繁 (429)，请稍后再试"
	}
	if errors.Is(err, ErrWishlistUnavailable) {
		return "愿望单接口不可用或愿望单为私密"
	}
	if errors.Is(err, ErrNetwork) {
		return "网络错误"
	}
	return err.Error()
}

func wishlistAppIDsOf(appIDSet map[int]bool) []int {
	appIDs := make([]int, 0, len(appIDSet))
	for id := range appIDSet {
		appIDs = append(appIDs, id)
	}
	sort.Ints(appIDs)
	return appIDs
}

func uniqueCompareCCs(validIDs []string, ccByID map[string]string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, cc := range ccListOf(validIDs, ccByID) {
		key := storeCC(cc)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, key)
	}
	return out
}

func (c *Client) ensureWishlistComparePrices(ctx context.Context, appIDSet map[int]bool, validIDs []string, ccByID map[string]string, onProgress ProgressFunc) (map[string]map[int]models.AppDetailItem, string) {
	if len(appIDSet) == 0 {
		return nil, ""
	}
	appIDs := wishlistAppIDsOf(appIDSet)
	ccList := uniqueCompareCCs(validIDs, ccByID)
	needAny := false
	for _, cc := range ccList {
		c.promoteWLCache(appIDs, cc)
		if len(c.uncachedIDs(appIDs, cc)) > 0 {
			needAny = true
			break
		}
	}
	if !needAny {
		return c.peekWishlistPricesByCC(appIDs, ccList), ""
	}
	if err := c.acquireStoreJob(ctx); err != nil {
		if isCanceled(err) {
			return c.peekWishlistPricesByCC(appIDs, ccList), ""
		}
		return c.peekWishlistPricesByCC(appIDs, ccList), storeWaitWarn(err)
	}
	defer c.releaseStoreJob()
	warn := ""
	for _, cc := range ccList {
		if abortCompare(ctx) != nil {
			break
		}
		need := c.uncachedIDs(appIDs, cc)
		if len(need) == 0 {
			continue
		}
		emitProgress(onProgress, 0, len(need), "", "正在补全愿望单价格…")
		_, w := c.runAppDetailsJob(ctx, appIDs, cc, cc, true, false, func(done, total, failed, success int, batch []models.AppDetailItem) {
			emitProgress(onProgress, done, total, "", "正在补全愿望单价格…")
		})
		if ctx.Err() == nil {
			failN := c.countPriceFailed(appIDs, cc)
			okN := c.countPriceOK(appIDs, cc)
			_ = c.classifyStoreFails(ctx, appIDs, cc, len(appIDs), len(appIDs), failN, okN, nil)
		}
		warn = joinWarn(warn, w)
	}
	return c.peekWishlistPricesByCC(appIDs, ccList), warn
}

func (c *Client) peekWishlistPrices(appIDSet map[int]bool, validIDs []string, ccByID map[string]string) map[string]map[int]models.AppDetailItem {
	if len(appIDSet) == 0 {
		return nil
	}
	return c.peekWishlistPricesByCC(wishlistAppIDsOf(appIDSet), ccListOf(validIDs, ccByID))
}

func (c *Client) peekWishlistPricesByCC(appIDs []int, ccList []string) map[string]map[int]models.AppDetailItem {
	out := make(map[string]map[int]models.AppDetailItem, len(ccList))
	seen := map[string]bool{}
	for _, cc := range ccList {
		key := storeCC(cc)
		if seen[key] {
			continue
		}
		seen[key] = true
		c.promoteWLCache(appIDs, key)
		out[key] = indexDetails(c.PeekStoreCache(appIDs, key))
	}
	return out
}

func buildWishlistIntersection(validIDs []string, libraries map[string]map[int]models.WishlistItem, names map[int]string, prices map[string]map[int]models.AppDetailItem, ccByID map[string]string) []models.WishlistCompareRow {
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
			if wishlistOwnerCount(appID, validIDs, libraries) >= 2 {
				appIDs = append(appIDs, appID)
			}
		}
	}
	sort.Ints(appIDs)
	rows := make([]models.WishlistCompareRow, 0, len(appIDs))
	for _, appID := range appIDs {
		rows = append(rows, buildWishlistRow(appID, pickWishlistName(appID, validIDs, libraries, names), validIDs, libraries, prices, ccByID))
	}
	return rows
}

func buildWishlistExclusive(validIDs []string, libraries map[string]map[int]models.WishlistItem, names map[int]string, prices map[string]map[int]models.AppDetailItem, ccByID map[string]string) []models.WishlistExclusiveBlock {
	blocks := make([]models.WishlistExclusiveBlock, 0)
	for _, id := range validIDs {
		lib := libraries[id]
		if lib == nil {
			continue
		}
		others := otherIDs(validIDs, id)
		appIDs := make([]int, 0)
		for appID := range lib {
			if !inAnyWishlist(appID, others, libraries) {
				appIDs = append(appIDs, appID)
			}
		}
		sort.Ints(appIDs)
		block := models.WishlistExclusiveBlock{SteamID: id}
		for _, appID := range appIDs {
			block.Items = append(block.Items, buildWishlistRow(appID, pickWishlistName(appID, validIDs, libraries, names), validIDs, libraries, prices, ccByID))
		}
		if len(block.Items) > 0 {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func buildWishlistUnion(validIDs []string, libraries map[string]map[int]models.WishlistItem, names map[int]string, prices map[string]map[int]models.AppDetailItem, ccByID map[string]string) []models.WishlistCompareRow {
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
	rows := make([]models.WishlistCompareRow, 0, len(appIDs))
	for _, appID := range appIDs {
		rows = append(rows, buildWishlistRow(appID, pickWishlistName(appID, validIDs, libraries, names), validIDs, libraries, prices, ccByID))
	}
	return rows
}

func buildWishlistRow(appID int, name string, validIDs []string, libraries map[string]map[int]models.WishlistItem, prices map[string]map[int]models.AppDetailItem, ccByID map[string]string) models.WishlistCompareRow {
	row := models.WishlistCompareRow{AppID: appID, Name: name}
	for _, id := range validIDs {
		cell := models.WishlistAccountCell{SteamID: id}
		if item, ok := libraries[id][appID]; ok {
			cell.HasGame = true
			cell.Priority = item.Priority
			cell.DateAdded = item.DateAdded
		}
		if d, ok := lookupCCPrice(prices, regionOrCN(ccByID[id]), appID); ok {
			cell.Price = d.Price
			cell.PriceCents = d.PriceCents
			cell.Currency = d.Currency
			cell.DiscountPercent = d.DiscountPercent
			cell.IsDiscounted = d.IsDiscounted
			cell.IsFree = d.IsFree
			cell.PriceFailed = d.PriceFailed
			if row.Price == "" && !row.IsFree && !row.PriceFailed {
				row.Price = d.Price
				row.PriceCents = d.PriceCents
				row.Currency = d.Currency
				row.DiscountPercent = d.DiscountPercent
				row.IsDiscounted = d.IsDiscounted
				row.IsFree = d.IsFree
				row.PriceFailed = d.PriceFailed
				row.Unsupported = d.Unsupported
				row.FailKind = d.FailKind
				row.FailReason = d.FailReason
			}
		}
		row.Cells = append(row.Cells, cell)
	}
	return row
}

func wishlistOwnerCount(appID int, ids []string, libraries map[string]map[int]models.WishlistItem) int {
	n := 0
	for _, id := range ids {
		if _, ok := libraries[id][appID]; ok {
			n++
		}
	}
	return n
}

func inAnyWishlist(appID int, ids []string, libraries map[string]map[int]models.WishlistItem) bool {
	for _, id := range ids {
		if _, ok := libraries[id][appID]; ok {
			return true
		}
	}
	return false
}

func pickWishlistName(appID int, ids []string, libraries map[string]map[int]models.WishlistItem, names map[int]string) string {
	if n := names[appID]; isRealAppName(n) {
		return n
	}
	for _, id := range ids {
		if item, ok := libraries[id][appID]; ok && isRealAppName(item.Name) {
			return item.Name
		}
	}
	if n := lookupAppName(appID); isRealAppName(n) {
		return n
	}
	return ""
}
