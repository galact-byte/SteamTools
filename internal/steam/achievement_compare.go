package steam

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"SteamTools/internal/models"
)

func (c *Client) CompareAchievements(ctx context.Context, steamIDsCSV, webKey string, appID int, onProgress ProgressFunc) (models.AchievementCompareResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.AchievementCompareResult{}, err
	}
	if webKey == "" {
		return models.AchievementCompareResult{}, ErrWebKeyRequired
	}
	if appID <= 0 {
		return models.AchievementCompareResult{}, ErrInvalidAppID
	}

	result := models.AchievementCompareResult{AppID: appID}
	profiles, _ := c.getPlayerSummariesBatch(ids, webKey)
	achByAccount := make(map[string]models.AchievementsResult)
	total := len(ids)

	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.AchievementCompareResult{}, err
		}
		emitProgress(onProgress, i+1, total, id, "正在获取成就…")
		acc := models.AchievementAccountResult{SteamID: id}
		if p, ok := profiles[id]; ok {
			acc.PersonaName = p.PersonaName
		}
		ach, err := c.GetGameAchievements(id, webKey, appID)
		if err != nil {
			acc.Status = compareStatusFailed
			acc.Message = achErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, acc.Message))
			result.Accounts = append(result.Accounts, acc)
			continue
		}
		if ach.TotalCount == 0 && ach.Warning != "" {
			acc.Status = compareStatusExcluded
			acc.Message = ach.Warning
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, acc.Message))
			result.Accounts = append(result.Accounts, acc)
			continue
		}
		if result.GameName == "" && ach.GameName != "" {
			result.GameName = ach.GameName
		}
		acc.Status = compareStatusOK
		acc.UnlockedCount = ach.UnlockedCount
		acc.TotalCount = ach.TotalCount
		acc.Message = "已纳入比对"
		for _, a := range ach.Achievements {
			if !a.Achieved {
				acc.Missing = append(acc.Missing, a)
			}
		}
		result.Accounts = append(result.Accounts, acc)
		result.ValidIDs = append(result.ValidIDs, id)
		achByAccount[id] = ach
	}

	if len(result.ValidIDs) == 0 {
		result.Skipped = true
		result.SkipReason = "所有账号均无法获取成就数据，游戏可能不支持成就"
		result.Messages = append(result.Messages, result.SkipReason)
		return result, nil
	}

	result.CommonUnlocked = findCommonUnlocked(result.ValidIDs, achByAccount)
	return result, nil
}

func achErrMsg(err error) string {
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

func findCommonUnlocked(validIDs []string, achByAccount map[string]models.AchievementsResult) []models.AchievementItem {
	if len(validIDs) == 0 {
		return nil
	}
	first := achByAccount[validIDs[0]]
	unlocked := make(map[string]models.AchievementItem)
	for _, a := range first.Achievements {
		if a.Achieved {
			unlocked[a.APIName] = a
		}
	}
	for _, id := range validIDs[1:] {
		ach := achByAccount[id]
		achSet := make(map[string]bool)
		for _, a := range ach.Achievements {
			if a.Achieved {
				achSet[a.APIName] = true
			}
		}
		for apiName := range unlocked {
			if !achSet[apiName] {
				delete(unlocked, apiName)
			}
		}
	}
	out := make([]models.AchievementItem, 0, len(unlocked))
	for _, a := range unlocked {
		out = append(out, a)
	}
	return out
}

func parseSingleOrMultiSteamIDs(raw string) ([]string, error) {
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
	return out, nil
}
