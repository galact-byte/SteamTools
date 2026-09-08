package steam

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"SteamTools/internal/models"
)

func (c *Client) CompareFriends(ctx context.Context, steamIDsCSV, webKey string, onProgress ProgressFunc) (models.FriendsCompareResult, error) {
	ids, err := parseSteamIDList(steamIDsCSV)
	if err != nil {
		return models.FriendsCompareResult{}, err
	}
	if webKey == "" {
		return models.FriendsCompareResult{}, ErrWebKeyRequired
	}

	result := models.FriendsCompareResult{}
	friendSets := make(map[string]map[string]models.FriendItem)
	total := len(ids)

	for i, id := range ids {
		if err := abortCompare(ctx); err != nil {
			return models.FriendsCompareResult{}, err
		}
		emitProgress(onProgress, i+1, total, id, "正在获取好友列表…")
		status := models.CompareAccountStatus{SteamID: id}
		friends, err := c.GetFriendList(id, webKey)
		if err != nil {
			status.Status = compareStatusFailed
			status.Message = friendsErrMsg(err)
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			continue
		}
		if friends.Warning != "" && len(friends.Friends) == 0 {
			status.Status = compareStatusExcluded
			status.Message = friends.Warning
			result.Messages = append(result.Messages, fmt.Sprintf("%s: %s", id, status.Message))
			result.Accounts = append(result.Accounts, status)
			continue
		}

		status.Status = compareStatusOK
		status.GameCount = len(friends.Friends)
		status.Message = "已纳入比对"
		result.Accounts = append(result.Accounts, status)
		result.ValidIDs = append(result.ValidIDs, id)

		set := make(map[string]models.FriendItem, len(friends.Friends))
		for _, f := range friends.Friends {
			set[f.SteamID] = f
		}
		friendSets[id] = set
	}

	if len(result.ValidIDs) < 2 {
		result.Messages = append(result.Messages, "有效参与比对的账号不足 2 个")
		return result, nil
	}

	result.Common = buildCommonFriends(result.ValidIDs, friendSets)
	result.Exclusive = buildExclusiveFriends(result.ValidIDs, friendSets)
	result.Union = buildUnionFriends(result.ValidIDs, friendSets)
	return result, nil
}

func friendsErrMsg(err error) string {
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

func buildCommonFriends(validIDs []string, sets map[string]map[string]models.FriendItem) []models.FriendCompareRow {
	if len(validIDs) < 2 {
		return nil
	}
	seen := make(map[string]bool)
	var common []string
	for _, id := range validIDs {
		for fid := range sets[id] {
			if seen[fid] {
				continue
			}
			seen[fid] = true
			if friendOwnerCount(fid, validIDs, sets) >= 2 {
				common = append(common, fid)
			}
		}
	}
	sort.Strings(common)
	return friendRows(common, validIDs, sets)
}

func buildExclusiveFriends(validIDs []string, sets map[string]map[string]models.FriendItem) []models.FriendsExclusiveBlock {
	blocks := make([]models.FriendsExclusiveBlock, 0)
	for _, id := range validIDs {
		set := sets[id]
		if set == nil {
			continue
		}
		others := otherIDs(validIDs, id)
		var exclusive []string
		for fid := range set {
			if !inAnyFriendSet(fid, others, sets) {
				exclusive = append(exclusive, fid)
			}
		}
		sort.Strings(exclusive)
		block := models.FriendsExclusiveBlock{SteamID: id}
		block.Friends = friendRows(exclusive, validIDs, sets)
		if len(block.Friends) > 0 {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

func buildUnionFriends(validIDs []string, sets map[string]map[string]models.FriendItem) []models.FriendCompareRow {
	seen := make(map[string]bool)
	var all []string
	for _, id := range validIDs {
		for fid := range sets[id] {
			if !seen[fid] {
				seen[fid] = true
				all = append(all, fid)
			}
		}
	}
	sort.Strings(all)
	return friendRows(all, validIDs, sets)
}

func friendRows(friendIDs, validIDs []string, sets map[string]map[string]models.FriendItem) []models.FriendCompareRow {
	rows := make([]models.FriendCompareRow, 0, len(friendIDs))
	for _, fid := range friendIDs {
		row := models.FriendCompareRow{SteamID: fid}
		for _, accID := range validIDs {
			if f, ok := sets[accID][fid]; ok {
				row.InAccounts = append(row.InAccounts, accID)
				if row.PersonaName == "" {
					row.PersonaName = f.PersonaName
					row.AvatarFull = f.AvatarFull
				}
			}
		}
		if row.PersonaName == "" {
			row.PersonaName = fid
		}
		rows = append(rows, row)
	}
	return rows
}

func friendOwnerCount(fid string, ids []string, sets map[string]map[string]models.FriendItem) int {
	n := 0
	for _, id := range ids {
		if _, ok := sets[id][fid]; ok {
			n++
		}
	}
	return n
}

func inAnyFriendSet(fid string, ids []string, sets map[string]map[string]models.FriendItem) bool {
	for _, id := range ids {
		if _, ok := sets[id][fid]; ok {
			return true
		}
	}
	return false
}
