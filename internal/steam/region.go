package steam

import "SteamTools/internal/settings"

func storeCC(cc string) string {
	return settings.StoreCC(cc)
}

func regionOrCN(cc string) string {
	return settings.NormalizeRegion(cc)
}
