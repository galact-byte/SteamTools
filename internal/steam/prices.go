package steam

import (
	"SteamTools/internal/models"
)

func (c *Client) peekPricesByCC(appIDs []int, ccList []string) map[string]map[int]models.AppDetailItem {
	out := make(map[string]map[int]models.AppDetailItem)
	seen := map[string]bool{}
	for _, cc := range ccList {
		key := storeCC(cc)
		if seen[key] {
			continue
		}
		seen[key] = true
		c.hydratePriceCache(appIDs, key)
		out[key] = indexDetails(c.detailsInOrder(appIDs, key))
	}
	return out
}

func uniqueAppIDsFromLibrary(libraries map[string]map[int]models.OwnedGameItem) []int {
	seen := map[int]bool{}
	out := make([]int, 0)
	for _, lib := range libraries {
		for appID := range lib {
			if !seen[appID] {
				seen[appID] = true
				out = append(out, appID)
			}
		}
	}
	return out
}

func lookupCCPrice(prices map[string]map[int]models.AppDetailItem, cc string, appID int) (models.AppDetailItem, bool) {
	m := prices[storeCC(cc)]
	if m == nil {
		return models.AppDetailItem{}, false
	}
	d, ok := m[appID]
	return d, ok
}

func ccListOf(ids []string, ccByID map[string]string) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, regionOrCN(ccByID[id]))
	}
	return out
}
