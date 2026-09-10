package steam

import (
	"testing"

	"SteamTools/internal/models"
)

func TestApplyChartEnrichmentFillsNameTagsPlayers(t *testing.T) {
	boards := []models.SteamChartBoard{
		{ID: "topsellers", Items: []models.SteamChartItem{{Rank: 1, AppID: 570, Name: ""}}},
	}
	applyChartEnrichment(boards, map[int]int{570: 900}, map[int]models.AppGenreItem{
		570: {AppID: 570, Name: "Dota 2", Genres: []string{"动作", "独立"}},
	}, map[int]int{570: 1234})
	it := boards[0].Items[0]
	if it.Name != "Dota 2" {
		t.Fatalf("name=%q", it.Name)
	}
	if it.Tags != "动作 / 独立" {
		t.Fatalf("tags=%q", it.Tags)
	}
	if !it.HasPeak || it.PeakPlayers != 900 {
		t.Fatalf("peak=%+v", it)
	}
	if !it.HasCurrent || it.CurrentPlayers != 1234 {
		t.Fatalf("current=%+v", it)
	}
}

func TestUpcomingOnlySkippedFromPlayers(t *testing.T) {
	boards := []models.SteamChartBoard{
		{ID: "upcoming", Items: []models.SteamChartItem{{AppID: 1}}},
		{ID: "topsellers", Items: []models.SteamChartItem{{AppID: 2}}},
	}
	skip := upcomingAppIDs(boards)
	if !skip[1] {
		t.Fatal("upcoming-only should skip players")
	}
	if skip[2] {
		t.Fatal("topsellers should not skip")
	}
}
