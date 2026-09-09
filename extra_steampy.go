package main

import (
	"SteamTools/internal/models"
	"SteamTools/internal/settings"
)

func (a *App) GetSteamPyStatus() models.SteamPyStatusDTO {
	return models.SteamPyStatusDTO{HasToken: settings.HasSteamPyToken()}
}

func (a *App) SaveSteamPyToken(token string) error {
	return settings.SaveSteamPyToken(token)
}

func (a *App) ClearSteamPyToken() error {
	return settings.ClearSteamPyToken()
}

func (a *App) TestSteamPyToken(token string) models.SteamPyTestResult {
	a.logProxy("SteamPy探测")
	return a.steam.TestSteamPyToken(token)
}

func (a *App) GetSteamPyList(page int, query string) (models.SteamPyListResult, error) {
	a.logProxy("SteamPy列表")
	return a.steam.GetSteamPyList(page, query)
}

func (a *App) GetSteamPyDetail(gameID string) (models.SteamPyDetailResult, error) {
	a.logProxy("SteamPy详情")
	return a.steam.GetSteamPyDetail(gameID)
}

func (a *App) MatchSteamPyByApp(appID int, gameName string) (models.SteamPyMatchResult, error) {
	return a.steam.MatchSteamPyByApp(appID, gameName)
}
