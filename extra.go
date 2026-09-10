package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"sort"
	"strings"

	"SteamTools/internal/fx"
	"SteamTools/internal/httpx"
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
	"SteamTools/internal/steam"

	"github.com/go-toast/toast"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/xuri/excelize/v2"
)

func (a *App) GetWishlistByAccountID(accountID string) (models.WishlistResult, error) {
	acc, _, ok := settings.FindAccount(a.config, accountID)
	if !ok {
		return models.WishlistResult{}, settings.ErrAccountNotFound
	}
	return a.steam.GetWishlistWithPrices(acc.SteamID, settings.StoreCC(acc.Region))
}

func (a *App) EnrichStorePrices(appIDsCSV, cc string) (models.AppDetailsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppDetailsResult{}, err
	}
	if len(ids) == 0 {
		return models.AppDetailsResult{}, nil
	}
	a.logProxy("商店信息")
	items, warn := a.steam.FetchAppDetailsWithProgress(ids, cc, func(done, total, failed, success int, batch []models.AppDetailItem) {
		a.emitStoreAndGenreProgress(done, total, failed, success, batch)
	})
	return models.AppDetailsResult{Items: items, Count: len(items), Warning: warn, Kind: kindFromWarn(warn)}, nil
}

func (a *App) EnrichWishlistPrices(appIDsCSV, cc string) (models.AppDetailsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppDetailsResult{}, err
	}
	if len(ids) == 0 {
		return models.AppDetailsResult{}, nil
	}
	region := settings.StoreCC(cc)
	a.logProxy("愿望单价格")
	items, warn := a.steam.FetchWishlistAppDetails(ids, region, func(done, total, failed, success int, batch []models.AppDetailItem) {
		a.emitOwnedProgress("wishlist-price-progress", "愿望单价格", done, total, failed, success, batch)
	})
	return models.AppDetailsResult{Items: items, Count: len(items), Warning: warn, Kind: kindFromWarn(warn)}, nil
}

func (a *App) EnrichAppReviews(appIDsCSV, cc string) (models.AppReviewsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppReviewsResult{}, err
	}
	if len(ids) == 0 {
		return models.AppReviewsResult{}, nil
	}
	a.logProxy("评测数据")
	items, warn := a.steam.FetchAppReviewsWithProgress(ids, cc, func(done, total, failed, success int, batch []models.AppReviewItem) {
		a.emitOwnedProgress("store-review-progress", "评测数据", done, total, failed, success, batch)
	})
	return models.AppReviewsResult{Items: items, Count: len(items), Warning: warn, Kind: kindFromWarn(warn)}, nil
}

func (a *App) logProxy(action string) {
	label, _ := httpx.EffectiveProxy(httpx.Current())
	runtime.LogInfo(a.ctx, fmt.Sprintf("%s 使用网络出口 %s", action, label))
}

func kindFromWarn(warn string) string {
	if strings.Contains(warn, "无法连接Steam商店") || strings.Contains(warn, "网络连接失败") {
		return "network"
	}
	if strings.Contains(warn, "接口限流") {
		return "ratelimit"
	}
	if strings.Contains(warn, "无数据") || strings.Contains(warn, "区域限制") {
		return "empty"
	}
	return ""
}

func (a *App) emitOwnedProgress(event, kind string, done, total, failed, success int, items interface{}) {
	pending := total - success - failed
	if pending < 0 {
		pending = 0
	}
	runtime.EventsEmit(a.ctx, event, map[string]interface{}{
		"current": done,
		"total":   total,
		"failed":  failed,
		"success": success,
		"pending": pending,
		"message": fmt.Sprintf("正在补全%s：成功%d个，失败%d个，剩余%d个，共%d个", kind, success, failed, pending, total),
		"items":   items,
	})
}

func (a *App) emitStoreAndGenreProgress(done, total, failed, success int, batch []models.AppDetailItem) {
	a.emitOwnedProgress("store-price-progress", "商店信息", done, total, failed, success, batch)
	ids := make([]int, 0, len(batch))
	for _, it := range batch {
		ids = append(ids, it.AppID)
	}
	a.emitOwnedProgress("store-genre-progress", "游戏标签", done, total, failed, success, a.steam.GenreSnapshot(ids))
}

func (a *App) CancelOwnedEnrich(kind string) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "review", "reviews":
		a.steam.CancelReviewEnrich()
	case "genre", "genres", "tag", "tags":
		a.steam.CancelStoreEnrich()
		a.steam.CancelGenreEnrich()
	case "wishlist", "wishlist-store":
		a.steam.CancelWishlistEnrich()
	default:
		a.steam.CancelStoreEnrich()
	}
}

func (a *App) RefreshOwnedStore(appID int, cc string) (models.AppDetailsResult, error) {
	if appID <= 0 {
		return models.AppDetailsResult{}, steam.ErrInvalidAppID
	}
	items, warn := a.steam.RefreshStoreItem(appID, cc)
	return models.AppDetailsResult{Items: items, Count: len(items), Warning: warn}, nil
}

func (a *App) RefreshOwnedReview(appID int, cc string) (models.AppReviewsResult, error) {
	if appID <= 0 {
		return models.AppReviewsResult{}, steam.ErrInvalidAppID
	}
	items, warn := a.steam.RefreshReviewItem(appID, cc)
	return models.AppReviewsResult{Items: items, Count: len(items), Warning: warn}, nil
}

func (a *App) PeekCachedStorePrices(appIDsCSV, cc string) (models.AppDetailsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppDetailsResult{}, err
	}
	items := a.steam.PeekStoreCache(ids, cc)
	return models.AppDetailsResult{Items: items, Count: len(items)}, nil
}

func (a *App) PeekCachedWishlistPrices(appIDsCSV, cc string) (models.AppDetailsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppDetailsResult{}, err
	}
	items := a.steam.PeekWishlistStoreCache(ids, settings.StoreCC(cc))
	return models.AppDetailsResult{Items: items, Count: len(items)}, nil
}

func (a *App) SeedOwnedQueryCache(steamID, dataJSON, at string) error {
	return a.steam.SeedOwnedQueryCache(steamID, dataJSON, at)
}

func (a *App) PeekCachedAppReviews(appIDsCSV, cc string) (models.AppReviewsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppReviewsResult{}, err
	}
	items := a.steam.PeekReviewCache(ids, cc)
	return models.AppReviewsResult{Items: items, Count: len(items)}, nil
}

func (a *App) PeekCachedAppGenres(appIDsCSV, cc string) (models.AppGenresResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppGenresResult{}, err
	}
	items := a.steam.PeekGenreCache(ids, cc)
	return models.AppGenresResult{Items: items, Count: len(items)}, nil
}

func (a *App) EnrichAppGenres(appIDsCSV, cc string) (models.AppGenresResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 10000)
	if err != nil {
		return models.AppGenresResult{}, err
	}
	if len(ids) == 0 {
		return models.AppGenresResult{}, nil
	}
	a.logProxy("游戏标签")
	items, warn := a.steam.FetchAppGenresWithProgress(ids, cc, func(done, total, failed, success int, batch []models.AppGenreItem) {
		a.emitOwnedProgress("store-genre-progress", "游戏标签", done, total, failed, success, batch)
	})
	return models.AppGenresResult{Items: items, Count: len(items), Warning: warn, Kind: kindFromWarn(warn)}, nil
}

func (a *App) GetAppGenres(appIDsCSV, cc string) (models.AppGenresResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 200)
	if err != nil {
		return models.AppGenresResult{}, err
	}
	if len(ids) == 0 {
		return models.AppGenresResult{Warning: "请输入 AppID"}, nil
	}
	items, err := a.steam.FetchAppGenres(ids, cc)
	if err != nil {
		return models.AppGenresResult{}, err
	}
	return models.AppGenresResult{Items: items, Count: len(items)}, nil
}

func (a *App) GetAccountsOverview() (models.AccountsOverviewResult, error) {
	out := models.AccountsOverviewResult{}
	total := len(a.config.Accounts)
	if total == 0 {
		return out, nil
	}
	for i, acc := range a.config.Accounts {
		a.emitBatchProgress(i+1, total, "", "正在汇总账号…")
		row := a.overviewOne(acc)
		out.Accounts = append(out.Accounts, row)
		if row.Status == "ok" {
			out.TotalGames += row.GameCount
			out.TotalPlaytime += row.TotalPlaytime
		} else if row.Message != "" {
			out.Messages = append(out.Messages, row.Label+": "+row.Message)
		}
	}
	out.AccountCount = len(out.Accounts)
	return out, nil
}

func (a *App) overviewOne(acc settings.Account) models.OverviewAccount {
	row := models.OverviewAccount{AccountID: acc.ID, Label: acc.Label, Status: "failed"}
	key, err := settings.ResolveWebKey(a.config, acc)
	if err != nil || key == "" {
		row.Message = "缺少 Web Key"
		return row
	}
	profile, err := a.steam.GetPlayerSummary(acc.SteamID, key)
	if err != nil {
		row.Message = "资料查询失败"
		return row
	}
	row.PersonaName = profile.Profile.PersonaName
	a.rememberSteamName(acc.SteamID, row.PersonaName)
	row.IsPublic = profile.Profile.IsPublic
	if !profile.Profile.IsPublic {
		row.Status = "private"
		row.Message = "资料未公开"
		return row
	}
	if badges, berr := a.steam.GetBadges(acc.SteamID, key); berr == nil {
		row.PlayerLevel = badges.PlayerLevel
	}
	owned, err := a.steam.GetOwnedGamesLite(acc.SteamID, key, false)
	if err != nil {
		row.Message = "游戏库不可用"
		return row
	}
	row.GameCount = owned.Count
	row.TotalPlaytime = steam.SumPlaytime(owned.Games)
	if bans, berr := a.steam.GetPlayerBans(acc.SteamID, key); berr == nil {
		row.VACBanned = bans.Ban.VACBanned
	}
	row.Status = "ok"
	row.Message = "正常"
	return row
}

func (a *App) SavePlainTextFile(defaultName, content, title string) (string, error) {
	return a.saveTextFile(defaultName, content, title, []runtime.FileFilter{
		{DisplayName: "文本文件", Pattern: "*.txt"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportTableCSV(payload models.TableExportDTO) (string, error) {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write(payload.Headers)
	for _, row := range payload.Rows {
		_ = w.Write(row)
	}
	w.Flush()
	name := payload.FileName
	if name == "" {
		name = "export"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".csv") {
		name += ".csv"
	}
	return a.saveTextFile(name, "\ufeff"+b.String(), "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportTableXLSX(payload models.TableExportDTO) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用未就绪")
	}
	name := payload.FileName
	if name == "" {
		name = "export"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".xlsx") {
		name += ".xlsx"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出 Excel",
		DefaultFilename: name,
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel 文件", Pattern: "*.xlsx"},
			{DisplayName: "所有文件", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	for i, h := range payload.Headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}
	for r, row := range payload.Rows {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, v)
		}
	}
	if err := f.SaveAs(path); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("写入 Excel 失败")
	}
	return path, nil
}

func excelSheetName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Sheet"
	}
	repl := strings.NewReplacer(":", " ", "/", " ", "\\", " ", "?", " ", "*", " ", "[", "(", "]", ")")
	name = repl.Replace(name)
	runes := []rune(name)
	if len(runes) > 31 {
		name = string(runes[:31])
	}
	return name
}

func (a *App) ExportTableSheetsXLSX(payload models.TableSheetsDTO) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用未就绪")
	}
	name := payload.FileName
	if name == "" {
		name = "stats_report"
	}
	if !strings.HasSuffix(strings.ToLower(name), ".xlsx") {
		name += ".xlsx"
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出统计报告",
		DefaultFilename: name,
		Filters: []runtime.FileFilter{
			{DisplayName: "Excel 文件", Pattern: "*.xlsx"},
			{DisplayName: "所有文件", Pattern: "*.*"},
		},
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if len(payload.Sheets) == 0 {
		return "", fmt.Errorf("无统计数据可导出")
	}
	f := excelize.NewFile()
	used := map[string]int{}
	first := true
	for _, sh := range payload.Sheets {
		sheet := excelSheetName(sh.Name)
		if n := used[sheet]; n > 0 {
			sheet = excelSheetName(fmt.Sprintf("%s_%d", sheet, n+1))
		}
		used[excelSheetName(sh.Name)]++
		if first {
			_ = f.SetSheetName(f.GetSheetName(0), sheet)
			first = false
		} else {
			_, _ = f.NewSheet(sheet)
		}
		for i, h := range sh.Headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			_ = f.SetCellValue(sheet, cell, h)
		}
		for r, row := range sh.Rows {
			for c, v := range row {
				cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
				_ = f.SetCellValue(sheet, cell, v)
			}
		}
	}
	if err := f.SaveAs(path); err != nil {
		_ = os.Remove(path)
		return "", fmt.Errorf("写入 Excel 失败")
	}
	return path, nil
}

func (a *App) ShowDesktopNotification(title, message, openURL string) error {
	n := toast.Notification{
		AppID:   `{1AC14E77-02E7-4E5D-B744-2EB1AE5198B7}\WindowsPowerShell\v1.0\powershell.exe`,
		Title:   title,
		Message: message,
	}
	if openURL != "" {
		n.Actions = []toast.Action{{Type: "protocol", Label: "打开商店", Arguments: openURL}}
	}
	if err := n.Push(); err != nil {
		return fmt.Errorf("桌面通知失败")
	}
	return nil
}

func (a *App) GetExchangeRates() models.ExchangeRatesDTO {
	regions, currencies := a.accountFXNeed()
	return fx.GetRates(regions, currencies)
}

func (a *App) RefreshExchangeRates() models.ExchangeRatesDTO {
	a.logProxy("汇率")
	regions, currencies := a.accountFXNeed()
	return fx.RefreshRates(regions, currencies)
}

func (a *App) SaveManualRates(manual map[string]float64) models.ExchangeRatesDTO {
	return fx.SaveManual(manual)
}

func (a *App) accountFXNeed() (regions []string, currencies []string) {
	if len(a.config.Accounts) == 0 {
		return []string{"CN"}, []string{"CNY"}
	}
	regSeen := map[string]bool{}
	curSeen := map[string]bool{"CNY": true}
	currencies = []string{"CNY"}
	for _, acc := range a.config.Accounts {
		r := settings.NormalizeRegion(acc.Region)
		if !regSeen[r] {
			regSeen[r] = true
			regions = append(regions, r)
		}
		c := fx.CurrencyForRegion(r)
		if !curSeen[c] {
			curSeen[c] = true
			currencies = append(currencies, c)
		}
	}
	sort.Strings(regions)
	return regions, currencies
}

func (a *App) GetNetworkSettings() models.NetworkSettingsDTO {
	s := httpx.Load()
	return toNetworkDTO(s)
}

func (a *App) SaveNetworkSettings(in models.NetworkSettingsDTO) (models.NetworkSettingsDTO, error) {
	s, err := httpx.Save(httpx.Settings{
		Enabled:    in.Enabled,
		Mode:       in.Mode,
		ProxyURL:   in.ProxyURL,
		TimeoutSec: in.TimeoutSec,
	})
	if err != nil {
		return toNetworkDTO(s), err
	}
	return toNetworkDTO(s), nil
}

func (a *App) TestProxyConnection() models.ProxyTestResult {
	return httpx.TestConnection()
}

func toNetworkDTO(s httpx.Settings) models.NetworkSettingsDTO {
	label, _ := httpx.EffectiveProxy(s)
	return models.NetworkSettingsDTO{
		Enabled:    s.Enabled,
		Mode:       s.Mode,
		ProxyURL:   s.ProxyURL,
		ProxyLabel: label,
		TimeoutSec: s.TimeoutSec,
	}
}

func (a *App) GetCacheStats() models.CacheKindStats {
	return a.steam.CacheStats()
}

func (a *App) ClearLocalCaches(kinds models.ClearCacheKinds) models.CacheKindStats {
	return a.steam.ClearCaches(kinds)
}

func (a *App) GetEggSettings() models.EggSettings {
	return settings.LoadEgg()
}

func (a *App) SaveEggSettings(s models.EggSettings) error {
	return settings.SaveEgg(s)
}

func (a *App) PeekStoreBrowseFeatured(cc, lang string) models.StoreBrowseFeaturedResult {
	return a.steam.PeekStoreBrowseFeatured(cc, lang)
}

func (a *App) GetStoreBrowseFeatured(cc, lang string) (models.StoreBrowseFeaturedResult, error) {
	a.logProxy("商店浏览")
	return a.steam.GetStoreBrowseFeatured(cc, lang)
}

func (a *App) SearchStoreBrowse(q models.StoreBrowseQuery) (models.StoreBrowseSearchResult, error) {
	if q.AdultOnly {
		a.logProxy("实验商店搜索")
	} else {
		a.logProxy("商店搜索")
	}
	return a.steam.SearchStoreBrowse(q)
}

func (a *App) PeekStoreBrowseTags() models.StoreBrowseTagListResult {
	return a.steam.PeekStoreBrowseTags()
}

func (a *App) GetStoreBrowseTags() (models.StoreBrowseTagListResult, error) {
	a.logProxy("商店标签")
	return a.steam.GetStoreBrowseTags()
}

func (a *App) GetStoreBrowseDetails(appID int, cc, lang string) (models.StoreBrowseDetailResult, error) {
	a.logProxy("商店详情")
	return a.steam.GetStoreBrowseDetails(appID, cc, lang)
}
