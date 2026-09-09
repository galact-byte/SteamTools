package main

import (
	"SteamTools/internal/models"
)

func (a *App) GetSmisExchange(q models.SmisExchangeQuery) (models.SmisExchangeResult, error) {
	a.logProxy("SMIS挂刀")
	return a.steam.GetSmisExchange(q)
}

func (a *App) GetSmisDetail(id, model int) (models.SmisExchangeDetail, error) {
	a.logProxy("SMIS详情")
	return a.steam.GetSmisDetail(id, model)
}
