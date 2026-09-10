package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"SteamTools/internal/credential"
	"SteamTools/internal/httpx"
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
	"SteamTools/internal/steam"
	"SteamTools/internal/steamlocal"
	"SteamTools/internal/wallhaven"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type WallhavenSearchOptions = wallhaven.SearchOptions
type WallhavenSearchResult = wallhaven.SearchResult

func (a *App) SearchWallhaven(o wallhaven.SearchOptions) (wallhaven.SearchResult, error) {
	return wallhaven.New().Search(context.Background(), o)
}

func (a *App) ApplyWallhavenWallpaper(imageURL string) (settings.WallpaperSettings, error) {
	data, err := wallhaven.New().FetchImage(context.Background(), imageURL)
	if err != nil {
		return settings.WallpaperSettings{}, err
	}
	return settings.SaveWallpaperImage(data)
}

type App struct {
	ctx    context.Context
	steam  *steam.Client
	config settings.Config
}

func NewApp() *App {
	return &App{steam: steam.NewClient()}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg, _ := settings.Load()
	a.config = cfg
	_ = httpx.Load()
	_ = settings.LoadEgg()
}

func (a *App) ValidateSteamID(steamID string) error {
	return steam.ValidateSteamID(strings.TrimSpace(steamID))
}

func (a *App) ListAccounts() models.AccountsStateDTO {
	out := models.AccountsStateDTO{
		ActiveAccountID: a.config.ActiveAccountID,
	}
	for _, acc := range a.config.Accounts {
		out.Accounts = append(out.Accounts, toAccountDTO(acc, acc.ID == a.config.ActiveAccountID, settings.HasWebKey(a.config, acc)))
	}
	return out
}

func toAccountDTO(acc settings.Account, active, hasKey bool) models.AccountDTO {
	label := acc.Label
	if label == "" {
		label = acc.SteamID
	}
	return models.AccountDTO{
		ID:        acc.ID,
		Label:     label,
		SteamID:   acc.SteamID,
		Region:    settings.NormalizeRegion(acc.Region),
		HasWebKey: hasKey,
		IsActive:  active,
		Level:     acc.Level,
		GameCount: acc.GameCount,
		CachedAt:  acc.CachedAt,
		SteamName: acc.SteamName,
	}
}

func (a *App) emitBatchProgress(current, total int, steamID, message string) {
	a.emitCompareProgress("")(current, total, steamID, message)
}

func (a *App) emitCompareProgress(kind string) steam.ProgressFunc {
	return func(current, total int, steamID, message string) {
		if a.ctx == nil {
			return
		}
		runtime.EventsEmit(a.ctx, "batch-progress", map[string]interface{}{
			"kind":    kind,
			"current": current,
			"total":   total,
			"steamId": steamID,
			"message": message,
		})
	}
}

func (a *App) CancelCompare(kind string) {
	a.steam.CancelCompare(kind)
}

func (a *App) refreshAccountCache(idx int) {
	if idx < 0 || idx >= len(a.config.Accounts) {
		return
	}
	acc := &a.config.Accounts[idx]
	if acc.SteamID == "" || !settings.HasWebKey(a.config, *acc) {
		return
	}
	key, err := settings.ResolveWebKey(a.config, *acc)
	if err != nil || key == "" {
		return
	}
	level := 0
	gameCount := 0
	if badges, err := a.steam.GetBadges(acc.SteamID, key); err == nil {
		level = badges.PlayerLevel
	}
	if owned, err := a.steam.GetOwnedGamesLite(acc.SteamID, key, false); err == nil {
		gameCount = owned.Count
	}
	if summary, err := a.steam.GetPlayerSummary(acc.SteamID, key); err == nil {
		if name := strings.TrimSpace(summary.Profile.PersonaName); name != "" {
			acc.SteamName = name
		}
	}
	acc.Level = level
	acc.GameCount = gameCount
	acc.CachedAt = time.Now().UTC().Format(time.RFC3339)
}

func (a *App) SetActiveAccount(id string) error {
	if _, _, ok := settings.FindAccount(a.config, id); !ok {
		return settings.ErrAccountNotFound
	}
	a.config.ActiveAccountID = id
	return settings.Save(a.config)
}

func (a *App) AddAccount(label, steamIDInput, webKey, region string) (models.AccountDTO, error) {
	steamIDInput = strings.TrimSpace(steamIDInput)
	webKey = strings.TrimSpace(webKey)
	label = strings.TrimSpace(label)
	// key 仅用于把自定义 URL 名解析为 SteamID；输入已是合法 SteamID64 时不需要联网，
	// 因此从本地 Steam 导入的账号可以在尚未填写任何 key 时先行添加。
	resolveKey := webKey
	if resolveKey == "" {
		resolveKey, _ = settings.GlobalWebKey(a.config)
	}
	if resolveKey == "" && steam.ValidateSteamID(steamIDInput) != nil {
		return models.AccountDTO{}, settings.ErrNoWebKey
	}
	resolved, err := a.steam.ResolveSteamIDInput(resolveKey, steamIDInput)
	if err != nil {
		return models.AccountDTO{}, err
	}
	if label == "" {
		label = resolved
	}
	acc := settings.Account{
		ID:        uuid.NewString(),
		Label:     label,
		SteamID:   resolved,
		Region:    settings.NormalizeRegion(region),
		UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	// 只有显式填写了账号级 key 才存账号级覆盖，否则留空走全局 key
	if webKey != "" {
		if err := settings.SetWebKey(&acc, webKey); err != nil {
			return models.AccountDTO{}, err
		}
		// 首次填写时顺带作为全局 key，避免用户下一个账号又要重填
		if a.config.GlobalWebKeyCipher == "" {
			if err := settings.SetGlobalWebKey(&a.config, webKey); err != nil {
				return models.AccountDTO{}, err
			}
		}
	}
	a.config.Accounts = append(a.config.Accounts, acc)
	if a.config.ActiveAccountID == "" {
		a.config.ActiveAccountID = acc.ID
	}
	if err := settings.Save(a.config); err != nil {
		return models.AccountDTO{}, err
	}
	return toAccountDTO(acc, acc.ID == a.config.ActiveAccountID, settings.HasWebKey(a.config, acc)), nil
}

// ListLocalSteamAccounts 读取本机 Steam 的登录记录，列出可一键导入的账号。
//
// 只读磁盘上的静态文件，不与 Steam 进程通信、不会拉起 Steam。
// 探测失败一律返回 Available=false + 说明文案，让前端静默降级到手动输入，
// 而不是抛错打断添加账号的流程。
// GetWallpaper 返回当前工作区背景设置，读不到时回落默认值。
func (a *App) GetWallpaper() settings.WallpaperSettings {
	return settings.LoadWallpaper()
}

// SaveWallpaperSettings 只写参数（遮罩/模糊/面板透明度/填充方式/开关），不动图片。
func (a *App) SaveWallpaperSettings(s settings.WallpaperSettings) (settings.WallpaperSettings, error) {
	cur := settings.LoadWallpaper()
	// 图片归属由后端掌握，前端传什么都不能改写。
	s.File = cur.File
	s.Stamp = cur.Stamp
	if err := settings.SaveWallpaper(s); err != nil {
		return settings.WallpaperSettings{}, err
	}
	return settings.LoadWallpaper(), nil
}

// ChooseWallpaperImage 弹文件选择框并落盘。取消选择时原样返回当前设置。
func (a *App) ChooseWallpaperImage() (settings.WallpaperSettings, error) {
	if a.ctx == nil {
		return settings.WallpaperSettings{}, fmt.Errorf("应用未就绪")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择背景图片",
		Filters: []runtime.FileFilter{
			{DisplayName: "图片 (*.png;*.jpg;*.jpeg;*.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.webp"},
		},
	})
	if err != nil {
		return settings.WallpaperSettings{}, err
	}
	if path == "" {
		return settings.LoadWallpaper(), nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return settings.WallpaperSettings{}, fmt.Errorf("读取图片失败: %w", err)
	}
	// 先看体积再读，避免把一个巨文件整个吹进内存。
	if info.Size() > settings.MaxWallpaperBytes {
		return settings.WallpaperSettings{}, settings.ErrWallpaperTooLarge
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return settings.WallpaperSettings{}, fmt.Errorf("读取图片失败: %w", err)
	}
	return settings.SaveWallpaperImage(data)
}

// ImportWallpaperDataURL 用于把旧版存在 localStorage 里的 base64 壁纸迁到磁盘，
// 迁移失败不应阻断启动，前端静默处理错误即可。
func (a *App) ImportWallpaperDataURL(dataURL string) (settings.WallpaperSettings, error) {
	idx := strings.Index(dataURL, ",")
	if idx < 0 || !strings.HasPrefix(dataURL, "data:image/") {
		return settings.WallpaperSettings{}, fmt.Errorf("不是合法的图片数据")
	}
	data, err := base64.StdEncoding.DecodeString(dataURL[idx+1:])
	if err != nil {
		return settings.WallpaperSettings{}, fmt.Errorf("图片数据损坏: %w", err)
	}
	return settings.SaveWallpaperImage(data)
}

// ClearWallpaperImage 删图但保留用户调好的参数。
func (a *App) ClearWallpaperImage() (settings.WallpaperSettings, error) {
	if err := settings.ClearWallpaper(); err != nil {
		return settings.WallpaperSettings{}, err
	}
	return settings.LoadWallpaper(), nil
}

func (a *App) ListLocalSteamAccounts() models.LocalSteamAccountsResult {
	accounts, err := steamlocal.ListAccounts()
	if err != nil {
		return models.LocalSteamAccountsResult{Available: false, Message: err.Error()}
	}
	if len(accounts) == 0 {
		return models.LocalSteamAccountsResult{Available: false, Message: "本机 Steam 没有登录过的账号记录"}
	}

	existing := make(map[string]bool, len(a.config.Accounts))
	for _, acc := range a.config.Accounts {
		existing[acc.SteamID] = true
	}

	out := models.LocalSteamAccountsResult{Available: true, Accounts: make([]models.LocalSteamAccountDTO, 0, len(accounts))}
	for _, acc := range accounts {
		item := models.LocalSteamAccountDTO{
			SteamID:      acc.SteamID64,
			AccountName:  acc.AccountName,
			PersonaName:  acc.PersonaName,
			AlreadyAdded: existing[acc.SteamID64],
		}
		if acc.LastLogin > 0 {
			item.LastLogin = time.Unix(acc.LastLogin, 0).UTC().Format(time.RFC3339)
		}
		out.Accounts = append(out.Accounts, item)
	}
	return out
}

// ImportLocalSteamAccounts 按 SteamID 批量导入本机 Steam 账号。
// 导入的账号不带账号级 key，统一走全局 key。
func (a *App) ImportLocalSteamAccounts(items []models.ImportLocalAccountRequest) (models.ImportLocalAccountsResult, error) {
	result := models.ImportLocalAccountsResult{}
	if len(items) == 0 {
		return result, nil
	}

	local, err := steamlocal.ListAccounts()
	if err != nil {
		return result, err
	}
	byID := make(map[string]steamlocal.LocalAccount, len(local))
	for _, acc := range local {
		byID[acc.SteamID64] = acc
	}
	existing := make(map[string]bool, len(a.config.Accounts))
	for _, acc := range a.config.Accounts {
		existing[acc.SteamID] = true
	}

	now := time.Now().UTC().Format(time.RFC3339)
	for _, item := range items {
		id := strings.TrimSpace(item.SteamID)
		if id == "" {
			continue
		}
		if existing[id] {
			result.Skipped++
			continue
		}
		source, ok := byID[id]
		if !ok {
			result.Failed = append(result.Failed, id)
			continue
		}
		if err := steam.ValidateSteamID(id); err != nil {
			result.Failed = append(result.Failed, id)
			continue
		}
		label := strings.TrimSpace(source.PersonaName)
		if label == "" {
			label = strings.TrimSpace(source.AccountName)
		}
		if label == "" {
			label = id
		}
		acc := settings.Account{
			ID:        uuid.NewString(),
			Label:     label,
			SteamID:   id,
			Region:    settings.NormalizeRegion(item.Region),
			UpdatedAt: now,
		}
		a.config.Accounts = append(a.config.Accounts, acc)
		if a.config.ActiveAccountID == "" {
			a.config.ActiveAccountID = acc.ID
		}
		existing[id] = true
		result.Imported++
	}

	if result.Imported > 0 {
		if err := settings.Save(a.config); err != nil {
			return result, err
		}
	}
	return result, nil
}

// HasGlobalWebKey 告诉前端全局 key 是否已配置（不回传明文）。
func (a *App) HasGlobalWebKey() bool {
	return a.config.GlobalWebKeyCipher != ""
}

// SetGlobalWebKey 保存全局 Web API Key；传空串表示清除。
func (a *App) SetGlobalWebKey(webKey string) error {
	if err := settings.SetGlobalWebKey(&a.config, webKey); err != nil {
		return err
	}
	return settings.Save(a.config)
}

func (a *App) UpdateAccount(id, label, steamIDInput, webKey, region string) error {
	acc, idx, ok := settings.FindAccount(a.config, id)
	if !ok {
		return settings.ErrAccountNotFound
	}
	label = strings.TrimSpace(label)
	steamIDInput = strings.TrimSpace(steamIDInput)
	webKey = strings.TrimSpace(webKey)

	if steamIDInput != "" {
		key := webKey
		if key == "" {
			var err error
			key, err = settings.ResolveWebKey(a.config, acc)
			if err != nil {
				return err
			}
		}
		resolved, err := a.steam.ResolveSteamIDInput(key, steamIDInput)
		if err != nil {
			return err
		}
		acc.SteamID = resolved
	}
	if label != "" {
		acc.Label = label
	}
	acc.Region = settings.NormalizeRegion(region)
	if webKey != "" {
		if err := settings.SetWebKey(&acc, webKey); err != nil {
			return err
		}
	}
	acc.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	a.config.Accounts[idx] = acc
	return settings.Save(a.config)
}

func (a *App) DeleteAccount(id string) error {
	idx := -1
	for i, acc := range a.config.Accounts {
		if acc.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return settings.ErrAccountNotFound
	}
	a.config.Accounts = append(a.config.Accounts[:idx], a.config.Accounts[idx+1:]...)
	if a.config.ActiveAccountID == id {
		a.config.ActiveAccountID = ""
		if len(a.config.Accounts) > 0 {
			a.config.ActiveAccountID = a.config.Accounts[0].ID
		}
	}
	return settings.Save(a.config)
}

func (a *App) ResolveVanityURL(vanity, webKey string) (models.ResolveVanityResult, error) {
	vanity = strings.TrimSpace(vanity)
	webKey = strings.TrimSpace(webKey)
	if webKey == "" {
		// 首次添加账号时还没有任何账号，因此先用全局 key，再回落到活动账号
		var kerr error
		if webKey, kerr = settings.GlobalWebKey(a.config); kerr != nil {
			return models.ResolveVanityResult{}, kerr
		}
	}
	if webKey == "" {
		acc, err := a.activeAccount()
		if err != nil {
			return models.ResolveVanityResult{}, settings.ErrNoWebKey
		}
		var kerr error
		if webKey, kerr = settings.ResolveWebKey(a.config, acc); kerr != nil {
			return models.ResolveVanityResult{}, kerr
		}
	}
	steamID, err := a.steam.ResolveVanityURL(webKey, vanity)
	if err != nil {
		return models.ResolveVanityResult{}, err
	}
	return models.ResolveVanityResult{SteamID: steamID, Vanity: vanity}, nil
}

func (a *App) RefreshAccountCache(id string) (models.AccountDTO, error) {
	_, idx, ok := settings.FindAccount(a.config, id)
	if !ok {
		return models.AccountDTO{}, settings.ErrAccountNotFound
	}
	a.refreshAccountCache(idx)
	if err := settings.Save(a.config); err != nil {
		return models.AccountDTO{}, err
	}
	acc := a.config.Accounts[idx]
	return toAccountDTO(acc, acc.ID == a.config.ActiveAccountID, settings.HasWebKey(a.config, acc)), nil
}

func (a *App) ExportAccountsBackup(password string) (models.AccountsExportDTO, error) {
	password = strings.TrimSpace(password)
	if password == "" {
		return models.AccountsExportDTO{}, fmt.Errorf("请设置备份密码")
	}
	salt, err := credential.NewBackupSalt()
	if err != nil {
		return models.AccountsExportDTO{}, err
	}
	out := models.AccountsExportDTO{
		Version:  2,
		Exported: time.Now().UTC().Format(time.RFC3339),
		Crypto: &models.AccountsBackupCrypto{
			Alg:  credential.BackupAlgName,
			KDF:  credential.BackupKDFName,
			Iter: credential.BackupKDFIter,
			Salt: salt,
		},
	}
	for _, acc := range a.config.Accounts {
		item := models.AccountExportItem{
			Label:   acc.Label,
			SteamID: acc.SteamID,
			Region:  settings.NormalizeRegion(acc.Region),
		}
		if acc.WebKeyCipher != "" {
			key, err := settings.GetWebKey(acc)
			if err == nil && key != "" {
				enc, err := credential.ProtectWithPassword(key, password, salt, credential.BackupKDFIter)
				if err != nil {
					return models.AccountsExportDTO{}, err
				}
				item.WebKeyEnc = enc
			}
		}
		out.Accounts = append(out.Accounts, item)
	}
	return out, nil
}

func decryptImportedKeys(payload *models.AccountsExportDTO, password string) error {
	if payload == nil {
		return nil
	}
	needs := payload.Crypto != nil && strings.TrimSpace(payload.Crypto.Salt) != ""
	if !needs {
		for _, it := range payload.Accounts {
			if strings.TrimSpace(it.WebKeyEnc) != "" {
				needs = true
				break
			}
		}
	}
	if !needs {
		return nil
	}
	password = strings.TrimSpace(password)
	if password == "" {
		return fmt.Errorf("请输入备份密码")
	}
	salt := ""
	iter := credential.BackupKDFIter
	if payload.Crypto != nil {
		salt = payload.Crypto.Salt
		if payload.Crypto.Iter > 0 {
			iter = payload.Crypto.Iter
		}
	}
	if salt == "" {
		return fmt.Errorf("备份缺少盐值，无法解密")
	}
	for i := range payload.Accounts {
		enc := strings.TrimSpace(payload.Accounts[i].WebKeyEnc)
		if enc == "" {
			continue
		}
		plain, err := credential.UnprotectWithPassword(enc, password, salt, iter)
		if err != nil {
			return err
		}
		payload.Accounts[i].WebKey = plain
		payload.Accounts[i].WebKeyEnc = ""
	}
	return nil
}

func (a *App) ImportAccountsBackup(jsonData string, merge bool, password string) (models.AccountsImportResult, error) {
	jsonData = strings.TrimSpace(jsonData)
	if jsonData == "" {
		return models.AccountsImportResult{}, fmt.Errorf("导入内容为空")
	}
	var payload models.AccountsExportDTO
	if err := json.Unmarshal([]byte(jsonData), &payload); err != nil {
		return models.AccountsImportResult{}, fmt.Errorf("JSON 格式无效")
	}
	if len(payload.Accounts) == 0 {
		return models.AccountsImportResult{}, fmt.Errorf("未找到账号数据")
	}
	if err := decryptImportedKeys(&payload, password); err != nil {
		return models.AccountsImportResult{}, err
	}

	result := models.AccountsImportResult{}
	if !merge {
		a.config.Accounts = nil
		a.config.ActiveAccountID = ""
	}

	for _, item := range payload.Accounts {
		item.Label = strings.TrimSpace(item.Label)
		item.SteamID = strings.TrimSpace(item.SteamID)
		item.WebKey = strings.TrimSpace(item.WebKey)
		if item.SteamID == "" {
			result.Skipped++
			result.Errors = append(result.Errors, "跳过：缺少 SteamID")
			continue
		}
		if err := steam.ValidateSteamID(item.SteamID); err != nil {
			result.Skipped++
			result.Errors = append(result.Errors, fmt.Sprintf("%s: 无效 SteamID", item.SteamID))
			continue
		}

		foundIdx := -1
		for i, acc := range a.config.Accounts {
			if acc.SteamID == item.SteamID {
				foundIdx = i
				break
			}
		}

		if foundIdx >= 0 {
			acc := a.config.Accounts[foundIdx]
			if item.Label != "" {
				acc.Label = item.Label
			}
			acc.Region = settings.NormalizeRegion(item.Region)
			if item.WebKey != "" {
				if err := settings.SetWebKey(&acc, item.WebKey); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("%s: Key 保存失败", item.SteamID))
					continue
				}
			}
			acc.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
			a.config.Accounts[foundIdx] = acc
			result.Updated++
			continue
		}

		if item.WebKey == "" {
			result.Skipped++
			result.Errors = append(result.Errors, fmt.Sprintf("%s: 新账号缺少 Web Key", item.SteamID))
			continue
		}
		label := item.Label
		if label == "" {
			label = item.SteamID
		}
		acc := settings.Account{
			ID:        uuid.NewString(),
			Label:     label,
			SteamID:   item.SteamID,
			Region:    settings.NormalizeRegion(item.Region),
			UpdatedAt: time.Now().UTC().Format(time.RFC3339),
		}
		if err := settings.SetWebKey(&acc, item.WebKey); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: Key 保存失败", item.SteamID))
			continue
		}
		a.config.Accounts = append(a.config.Accounts, acc)
		result.Added++
	}

	if a.config.ActiveAccountID == "" && len(a.config.Accounts) > 0 {
		a.config.ActiveAccountID = a.config.Accounts[0].ID
	}
	if err := settings.Save(a.config); err != nil {
		return result, err
	}
	return result, nil
}

func (a *App) SaveAccountsBackupFile(password string) (string, error) {
	payload, err := a.ExportAccountsBackup(password)
	if err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	return a.saveTextFile("steamtools_accounts_backup.json", string(data), "导出账号备份", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ImportAccountsBackupFile(merge bool, password string) (models.AccountsImportResult, error) {
	if a.ctx == nil {
		return models.AccountsImportResult{}, fmt.Errorf("应用未就绪")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "导入账号备份",
		Filters: []runtime.FileFilter{
			{DisplayName: "JSON 文件", Pattern: "*.json"},
			{DisplayName: "所有文件", Pattern: "*.*"},
		},
	})
	if err != nil {
		return models.AccountsImportResult{}, err
	}
	if path == "" {
		return models.AccountsImportResult{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return models.AccountsImportResult{}, fmt.Errorf("读取文件失败: %w", err)
	}
	return a.ImportAccountsBackup(string(data), merge, password)
}

func (a *App) regionMap() map[string]string {
	m := make(map[string]string, len(a.config.Accounts))
	for _, acc := range a.config.Accounts {
		m[acc.SteamID] = settings.NormalizeRegion(acc.Region)
	}
	return m
}

func (a *App) activeRegion() string {
	acc, err := a.activeAccount()
	if err != nil {
		return "CN"
	}
	return settings.NormalizeRegion(acc.Region)
}

func (a *App) activeAccount() (settings.Account, error) {
	acc, err := settings.ActiveAccount(a.config)
	if err != nil {
		return settings.Account{}, err
	}
	return acc, nil
}

func (a *App) activeCredentials() (steamID, webKey string, err error) {
	acc, err := a.activeAccount()
	if err != nil {
		return "", "", err
	}
	key, err := settings.ResolveWebKey(a.config, acc)
	if err != nil {
		return "", "", err
	}
	if key == "" {
		return "", "", steam.ErrWebKeyRequired
	}
	return acc.SteamID, key, nil
}

func (a *App) GetPlayerSummary() (models.ProfileResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.ProfileResult{}, err
	}
	result, err := a.steam.GetPlayerSummary(sid, key)
	if err == nil {
		a.rememberSteamName(sid, result.Profile.PersonaName)
	}
	return result, err
}

func (a *App) rememberSteamName(steamID, name string) {
	name = strings.TrimSpace(name)
	if steamID == "" || name == "" {
		return
	}
	changed := false
	for i := range a.config.Accounts {
		if a.config.Accounts[i].SteamID != steamID {
			continue
		}
		if a.config.Accounts[i].SteamName == name {
			return
		}
		a.config.Accounts[i].SteamName = name
		changed = true
	}
	if changed {
		_ = settings.Save(a.config)
	}
}

func (a *App) GetOwnedGames() (models.OwnedGamesResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.OwnedGamesResult{}, err
	}
	return a.steam.GetOwnedGames(sid, key, a.activeRegion())
}

func (a *App) GetWishlist() (models.WishlistResult, error) {
	sid, _, err := a.activeCredentials()
	if err != nil {
		return models.WishlistResult{}, err
	}
	return a.steam.GetWishlist(sid, a.activeRegion())
}

func (a *App) firstWebKey() (string, error) {
	if acc, err := a.activeAccount(); err == nil {
		key, err := settings.ResolveWebKey(a.config, acc)
		if err == nil && key != "" {
			return key, nil
		}
	}
	if key, err := settings.GlobalWebKey(a.config); err == nil && key != "" {
		return key, nil
	}
	for _, acc := range a.config.Accounts {
		key, err := settings.GetWebKey(acc)
		if err == nil && key != "" {
			return key, nil
		}
	}
	return "", steam.ErrWebKeyRequired
}

func (a *App) GetSteamLevel(steamID string) (models.SteamLevelResult, error) {
	key, err := a.firstWebKey()
	if err != nil {
		return models.SteamLevelResult{}, err
	}
	return a.steam.GetSteamLevel(strings.TrimSpace(steamID), key)
}

func (a *App) GetBadges() (models.BadgesResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.BadgesResult{}, err
	}
	return a.steam.GetBadges(sid, key)
}

func (a *App) GetPlayerAchievements(appID int) (models.AchievementsResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.AchievementsResult{}, err
	}
	return a.steam.GetGameAchievements(sid, key, appID)
}

func (a *App) GetRecentlyPlayedGames() (models.RecentGamesResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.RecentGamesResult{}, err
	}
	return a.steam.GetRecentlyPlayedGames(sid, key)
}

func (a *App) GetUserStatsForGame(appID int) (models.GameStatsResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.GameStatsResult{}, err
	}
	return a.steam.GetUserStatsForGame(sid, key, appID)
}

func (a *App) GetNewsForApp(appID int) (models.NewsResult, error) {
	if appID <= 0 {
		return models.NewsResult{}, steam.ErrInvalidAppID
	}
	return a.steam.GetNewsForApp(appID)
}

func (a *App) PeekSteamNews() models.NewsResult {
	return a.steam.PeekSteamNews()
}

func (a *App) GetSteamNews() (models.NewsResult, error) {
	a.logProxy("Steam新闻")
	return a.steam.GetSteamNews()
}

func (a *App) PeekHumbleBundles() models.HumbleBundleListResult {
	return a.steam.PeekHumbleBundles()
}

func (a *App) GetHumbleBundles() (models.HumbleBundleListResult, error) {
	a.logProxy("Humble捆绑")
	return a.steam.GetHumbleBundles()
}

func (a *App) PeekHumbleBundleDetail(path string) models.HumbleBundleDetailResult {
	return a.steam.PeekHumbleBundleDetail(path)
}

func (a *App) GetHumbleBundleDetail(path string) (models.HumbleBundleDetailResult, error) {
	a.logProxy("Humble捆绑详情")
	return a.steam.GetHumbleBundleDetail(path)
}

func (a *App) PeekHikariShops() models.HikariShopListResult {
	return a.steam.PeekHikariShops()
}

func (a *App) GetHikariShops() (models.HikariShopListResult, error) {
	a.logProxy("Hikari Field货架")
	return a.steam.GetHikariShops()
}

func (a *App) PeekHikariShopDetail(slug string) models.HikariShopDetailResult {
	return a.steam.PeekHikariShopDetail(slug)
}

func (a *App) GetHikariShopDetail(slug string) (models.HikariShopDetailResult, error) {
	a.logProxy("Hikari Field详情")
	return a.steam.GetHikariShopDetail(slug)
}

func (a *App) PeekSteamGalList(kind string, page int) models.SteamGalListResult {
	return a.steam.PeekSteamGalList(kind, page)
}

func (a *App) GetSteamGalList(kind string, page int) (models.SteamGalListResult, error) {
	a.logProxy("SteamGalgame列表")
	return a.steam.GetSteamGalList(kind, page)
}

func (a *App) PeekSteamGalDetail(slug string) models.SteamGalDetailResult {
	return a.steam.PeekSteamGalDetail(slug)
}

func (a *App) GetSteamGalDetail(slug string) (models.SteamGalDetailResult, error) {
	a.logProxy("SteamGalgame详情")
	return a.steam.GetSteamGalDetail(slug)
}

func (a *App) PeekDlsiteList(q models.DlsiteListQuery) models.DlsiteListResult {
	return a.steam.PeekDlsiteList(q)
}

func (a *App) GetDlsiteList(q models.DlsiteListQuery) (models.DlsiteListResult, error) {
	a.logProxy("DLsite列表")
	return a.steam.GetDlsiteList(q)
}

func (a *App) PeekDlsiteProduct(workno string) models.DlsiteProductResult {
	return a.steam.PeekDlsiteProduct(workno)
}

func (a *App) GetDlsiteProduct(workno string) (models.DlsiteProductResult, error) {
	a.logProxy("DLsite商品")
	return a.steam.GetDlsiteProduct(workno)
}

func (a *App) PeekBannedGames() models.BannedGamesResult {
	return a.steam.PeekBannedGames()
}

func (a *App) GetBannedGames() (models.BannedGamesResult, error) {
	a.logProxy("封禁下架目录")
	return a.steam.GetBannedGames()
}

func (a *App) PeekBannedGameDetail(id string) models.BannedGameDetailResult {
	return a.steam.PeekBannedGameDetail(id)
}

func (a *App) GetBannedGameDetail(id string) (models.BannedGameDetailResult, error) {
	a.logProxy("封禁下架详情")
	return a.steam.GetBannedGameDetail(id)
}

func (a *App) GetNumberOfCurrentPlayers(appID int) (models.PlayersOnlineResult, error) {
	if appID <= 0 {
		return models.PlayersOnlineResult{}, steam.ErrInvalidAppID
	}
	return a.steam.GetNumberOfCurrentPlayers(appID)
}

func (a *App) PeekSteamCharts() models.SteamChartsResult {
	return a.steam.PeekSteamCharts()
}

func (a *App) GetSteamCharts() (models.SteamChartsResult, error) {
	a.logProxy("Steam榜单")
	return a.steam.GetSteamCharts()
}

func (a *App) GetAppReviews(appIDsCSV, cc string) (models.AppReviewsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 50)
	if err != nil {
		return models.AppReviewsResult{}, err
	}
	if len(ids) == 0 {
		return models.AppReviewsResult{Warning: "请输入 AppID，多个用逗号分隔"}, nil
	}
	a.logProxy("游戏评测")
	items, warn := a.steam.FetchAppReviews(ids, cc)
	return models.AppReviewsResult{Items: items, Count: len(items), Warning: warn}, nil
}

func (a *App) parseAppIDs(appIDsCSV string, max int) ([]int, error) {
	appIDsCSV = strings.TrimSpace(appIDsCSV)
	if appIDsCSV == "" {
		return nil, nil
	}
	parts := strings.Split(appIDsCSV, ",")
	ids := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		id, err := strconv.Atoi(p)
		if err != nil || id <= 0 {
			return nil, steam.ErrInvalidAppID
		}
		ids = append(ids, id)
	}
	if len(ids) > max {
		return nil, fmt.Errorf("单次最多查询 %d 个 AppID", max)
	}
	return ids, nil
}

func (a *App) GetAppDetails(appIDsCSV, cc string) (models.AppDetailsResult, error) {
	ids, err := a.parseAppIDs(appIDsCSV, 200)
	if err != nil {
		return models.AppDetailsResult{}, err
	}
	if len(ids) == 0 {
		return models.AppDetailsResult{Warning: "请输入 AppID，多个用逗号分隔"}, nil
	}
	a.logProxy("游戏信息")
	items, warn := a.steam.FetchAppDetails(ids, cc)
	return models.AppDetailsResult{Items: items, Count: len(items), Warning: warn}, nil
}

func (a *App) GetFriendList() (models.FriendsResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.FriendsResult{}, err
	}
	return a.steam.GetFriendList(sid, key)
}

func (a *App) GetPlayerBans() (models.BansResult, error) {
	sid, key, err := a.activeCredentials()
	if err != nil {
		return models.BansResult{}, err
	}
	a.logProxy("VAC封禁")
	result, err := a.steam.RefreshPlayerBans(sid, key)
	if err == nil && result.Ban.PersonaName != "" {
		a.rememberSteamName(sid, result.Ban.PersonaName)
	}
	return result, err
}

func (a *App) CompareGameLibraries(steamIDsCSV string, includeZeroPlaytimeFree bool) (models.LibraryCompareResult, error) {
	_, key, err := a.activeCredentials()
	if err != nil {
		return models.LibraryCompareResult{}, err
	}
	ctx := a.steam.ReplaceCompareCtx("library")
	result, err := a.steam.CompareGameLibraries(ctx, steamIDsCSV, key, includeZeroPlaytimeFree, a.regionMap(), a.emitCompareProgress("library"))
	if err != nil {
		return result, err
	}
	a.attachLibraryLabels(&result)
	return result, nil
}

func (a *App) ExportLibraryCompareJSON(result models.LibraryCompareResult) (string, error) {
	a.attachLibraryLabels(&result)
	content, err := steam.LibraryCompareToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("library_compare.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportLibraryCompareCSV(result models.LibraryCompareResult) (string, error) {
	a.attachLibraryLabels(&result)
	content, err := steam.LibraryCompareToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("library_compare.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) CompareWishlists(steamIDsCSV string) (models.WishlistCompareResult, error) {
	ctx := a.steam.ReplaceCompareCtx("wishlist")
	result, err := a.steam.CompareWishlists(ctx, steamIDsCSV, a.regionMap(), a.emitCompareProgress("wishlist"))
	if err != nil {
		return result, err
	}
	a.attachWishlistLabels(&result)
	return result, nil
}

func (a *App) ExportWishlistCompareJSON(result models.WishlistCompareResult) (string, error) {
	a.attachWishlistLabels(&result)
	content, err := steam.WishlistCompareToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist_compare.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportWishlistCompareCSV(result models.WishlistCompareResult) (string, error) {
	a.attachWishlistLabels(&result)
	content, err := steam.WishlistCompareToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist_compare.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ComparePlaytimeStats(steamIDsCSV string, includeZeroPlaytimeFree bool) (models.PlaytimeStatsResult, error) {
	_, key, err := a.activeCredentials()
	if err != nil {
		return models.PlaytimeStatsResult{}, err
	}
	ctx := a.steam.ReplaceCompareCtx("playtime")
	result, err := a.steam.ComparePlaytimeStats(ctx, steamIDsCSV, key, includeZeroPlaytimeFree, a.emitCompareProgress("playtime"))
	if err != nil {
		return result, err
	}
	a.attachPlaytimeLabels(&result)
	return result, nil
}

func (a *App) ExportPlaytimeStatsJSON(result models.PlaytimeStatsResult) (string, error) {
	a.attachPlaytimeLabels(&result)
	content, err := steam.PlaytimeStatsToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("playtime_stats.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportPlaytimeStatsCSV(result models.PlaytimeStatsResult) (string, error) {
	a.attachPlaytimeLabels(&result)
	content, err := steam.PlaytimeStatsToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("playtime_stats.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) CompareAchievements(steamIDsCSV string, appID int) (models.AchievementCompareResult, error) {
	_, key, err := a.activeCredentials()
	if err != nil {
		return models.AchievementCompareResult{}, err
	}
	ctx := a.steam.ReplaceCompareCtx("achievement")
	result, err := a.steam.CompareAchievements(ctx, steamIDsCSV, key, appID, a.emitCompareProgress("achievement"))
	if err != nil {
		return result, err
	}
	a.attachAchievementLabels(&result)
	return result, nil
}

func (a *App) ExportAchievementCompareJSON(result models.AchievementCompareResult) (string, error) {
	a.attachAchievementLabels(&result)
	content, err := steam.AchievementCompareToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("achievement_compare.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) InspectAccounts(steamIDsCSV string) (models.AccountInspectResult, error) {
	_, key, err := a.activeCredentials()
	if err != nil {
		return models.AccountInspectResult{}, err
	}
	ctx := a.steam.ReplaceCompareCtx("inspect")
	result, err := a.steam.InspectAccounts(ctx, steamIDsCSV, key, a.emitCompareProgress("inspect"))
	if err != nil {
		return result, err
	}
	a.attachInspectLabels(&result)
	return result, nil
}

func (a *App) ExportAccountInspectJSON(result models.AccountInspectResult) (string, error) {
	a.attachInspectLabels(&result)
	content, err := steam.AccountInspectToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("account_inspect.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportAccountInspectCSV(result models.AccountInspectResult) (string, error) {
	a.attachInspectLabels(&result)
	content, err := steam.AccountInspectToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("account_inspect.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) CompareFriends(steamIDsCSV string) (models.FriendsCompareResult, error) {
	_, key, err := a.activeCredentials()
	if err != nil {
		return models.FriendsCompareResult{}, err
	}
	ctx := a.steam.ReplaceCompareCtx("friends")
	result, err := a.steam.CompareFriends(ctx, steamIDsCSV, key, a.emitCompareProgress("friends"))
	if err != nil {
		return result, err
	}
	a.attachFriendsLabels(&result)
	return result, nil
}

func (a *App) ExportFriendsCompareJSON(result models.FriendsCompareResult) (string, error) {
	a.attachFriendsLabels(&result)
	content, err := steam.FriendsCompareToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("friends_compare.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportOwnedGamesJSON() (string, error) {
	result, err := a.GetOwnedGames()
	if err != nil {
		return "", err
	}
	content, err := steam.OwnedGamesToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("owned_games.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportOwnedGamesCSV() (string, error) {
	result, err := a.GetOwnedGames()
	if err != nil {
		return "", err
	}
	content, err := steam.OwnedGamesToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("owned_games.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportWishlistJSON() (string, error) {
	result, err := a.GetWishlist()
	if err != nil {
		return "", err
	}
	content, err := steam.WishlistToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportWishlistCSV() (string, error) {
	result, err := a.GetWishlist()
	if err != nil {
		return "", err
	}
	content, err := steam.WishlistToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportWishlistFromResultJSON(result models.WishlistResult) (string, error) {
	content, err := steam.WishlistToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportWishlistFromResultCSV(result models.WishlistResult) (string, error) {
	content, err := steam.WishlistToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("wishlist.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportOwnedGamesFromResultJSON(result models.OwnedGamesResult) (string, error) {
	content, err := steam.OwnedGamesToJSON(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("owned_games.json", content, "导出 JSON", []runtime.FileFilter{
		{DisplayName: "JSON 文件", Pattern: "*.json"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) ExportOwnedGamesFromResultCSV(result models.OwnedGamesResult) (string, error) {
	content, err := steam.OwnedGamesToCSV(result)
	if err != nil {
		return "", err
	}
	return a.saveTextFile("owned_games.csv", content, "导出 CSV", []runtime.FileFilter{
		{DisplayName: "CSV 文件", Pattern: "*.csv"},
		{DisplayName: "所有文件", Pattern: "*.*"},
	})
}

func (a *App) saveTextFile(defaultName, content, title string, filters []runtime.FileFilter) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("应用未就绪")
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultName,
		Filters:         filters,
	})
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", nil
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("写入文件失败: %w", err)
	}
	return path, nil
}
