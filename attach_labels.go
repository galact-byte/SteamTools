package main

import (
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

func (a *App) accountLabel(steamID string) string {
	return settings.AccountLabel(a.config, steamID)
}

func (a *App) attachCompareStatusLabels(accounts []models.CompareAccountStatus) {
	for i := range accounts {
		accounts[i].Label = a.accountLabel(accounts[i].SteamID)
	}
}

func (a *App) attachLibraryLabels(r *models.LibraryCompareResult) {
	if r == nil {
		return
	}
	a.attachCompareStatusLabels(r.Accounts)
	for i := range r.Exclusive {
		r.Exclusive[i].Label = a.accountLabel(r.Exclusive[i].SteamID)
	}
}

func (a *App) attachWishlistLabels(r *models.WishlistCompareResult) {
	if r == nil {
		return
	}
	a.attachCompareStatusLabels(r.Accounts)
	for i := range r.Exclusive {
		r.Exclusive[i].Label = a.accountLabel(r.Exclusive[i].SteamID)
	}
}

func (a *App) attachPlaytimeLabels(r *models.PlaytimeStatsResult) {
	if r == nil {
		return
	}
	for i := range r.Accounts {
		r.Accounts[i].Label = a.accountLabel(r.Accounts[i].SteamID)
	}
}

func (a *App) attachAchievementLabels(r *models.AchievementCompareResult) {
	if r == nil {
		return
	}
	for i := range r.Accounts {
		r.Accounts[i].Label = a.accountLabel(r.Accounts[i].SteamID)
	}
}

func (a *App) attachFriendsLabels(r *models.FriendsCompareResult) {
	if r == nil {
		return
	}
	a.attachCompareStatusLabels(r.Accounts)
	for i := range r.Exclusive {
		r.Exclusive[i].Label = a.accountLabel(r.Exclusive[i].SteamID)
	}
}

func (a *App) attachInspectLabels(r *models.AccountInspectResult) {
	if r == nil {
		return
	}
	for i := range r.Rows {
		r.Rows[i].Label = a.accountLabel(r.Rows[i].SteamID)
	}
}
