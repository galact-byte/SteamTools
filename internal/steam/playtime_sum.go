package steam

import (
	"SteamTools/internal/models"
)

func SumPlaytime(games []models.OwnedGameItem) int {
	total := 0
	for _, g := range games {
		total += g.PlaytimeForever
	}
	return total
}
