package steam

import (
	"context"
	"errors"
	"fmt"

	"SteamTools/internal/models"
)

func (c *Client) InspectAccounts(ctx context.Context, steamIDsCSV, webKey string, onProgress ProgressFunc) (models.AccountInspectResult, error) {
	ids, err := parseSingleOrMultiSteamIDs(steamIDsCSV)
	if err != nil {
		return models.AccountInspectResult{}, err
	}
	if len(ids) == 0 {
		return models.AccountInspectResult{}, fmt.Errorf("请至少输入 1 个 SteamID64")
	}
	if webKey == "" {
		return models.AccountInspectResult{}, ErrWebKeyRequired
	}

	result := models.AccountInspectResult{}
	total := len(ids)
	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.AccountInspectResult{}, err
		}
		emitProgress(onProgress, i+1, total, id, "正在检查账号…")
		row := models.AccountInspectRow{SteamID: id}
		profile, err := c.GetPlayerSummary(id, webKey)
		if err != nil {
			row.Status = compareStatusFailed
			row.Message = inspectErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, row.Message))
			result.Rows = append(result.Rows, row)
			continue
		}
		row.PersonaName = profile.Profile.PersonaName
		row.TimeCreated = profile.Profile.TimeCreated
		row.IsPublic = profile.Profile.IsPublic
		if !profile.Profile.IsPublic {
			row.Status = compareStatusExcluded
			row.Message = "账号资料未公开"
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, row.Message))
			result.Rows = append(result.Rows, row)
			continue
		}

		badges, _ := c.GetBadges(id, webKey)
		row.PlayerLevel = badges.PlayerLevel

		owned, err := c.GetOwnedGamesLite(id, webKey, false)
		if err != nil {
			row.Status = compareStatusFailed
			row.Message = inspectErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, row.Message))
			result.Rows = append(result.Rows, row)
			continue
		}
		row.GameCount = owned.Count

		bans, _ := c.GetPlayerBans(id, webKey)
		row.VACBanned = bans.Ban.VACBanned
		row.NumberOfVACBans = bans.Ban.NumberOfVACBans
		row.NumberOfGameBans = bans.Ban.NumberOfGameBans

		row.Status = compareStatusOK
		row.Message = "查询成功"
		result.Rows = append(result.Rows, row)
	}
	return result, nil
}

func inspectErrMsg(err error) string {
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
