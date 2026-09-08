package steam

import (
	"context"
	"fmt"

	"SteamTools/internal/models"
)

func (c *Client) fetchPricesByCC(ctx context.Context, appIDs []int, ccList []string, onProgress ProgressFunc) (map[string]map[int]models.AppDetailItem, string) {
	out := make(map[string]map[int]models.AppDetailItem)
	warn := ""
	seen := map[string]bool{}
	type ccNeed struct {
		cc   string
		need []int
	}
	jobs := make([]ccNeed, 0)
	grand := 0
	for _, cc := range ccList {
		key := storeCC(cc)
		if seen[key] {
			continue
		}
		seen[key] = true
		c.hydratePriceCache(appIDs, key)
		need := c.uncachedIDs(appIDs, key)
		if len(need) == 0 {
			out[key] = indexDetails(c.detailsInOrder(appIDs, key))
			continue
		}
		jobs = append(jobs, ccNeed{cc: key, need: need})
		grand += len(need)
	}
	if grand > 0 {
		emitProgress(onProgress, 0, grand, "", fmt.Sprintf("正在补全商店价格 %d/%d", 0, grand))
	}
	done := 0
	for _, job := range jobs {
		if err := abortCompare(ctx); err != nil {
			return out, warn
		}
		base := done
		items, w := c.FetchAppDetailsWithCtx(ctx, job.need, job.cc, func(cur, total, failed, success int, batch []models.AppDetailItem) {
			n := base + cur
			if n > grand {
				n = grand
			}
			emitProgress(onProgress, n, grand, "", fmt.Sprintf("正在补全商店价格 %d/%d", n, grand))
		})
		_ = items
		done += len(job.need)
		out[job.cc] = indexDetails(c.detailsInOrder(appIDs, job.cc))
		warn = joinWarn(warn, w)
	}
	return out, warn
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
