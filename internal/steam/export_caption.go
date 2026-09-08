package steam

import (
	"strings"

	"SteamTools/internal/models"
)

func formatExportCaption(label, steamID string) string {
	steamID = strings.TrimSpace(steamID)
	label = strings.TrimSpace(label)
	if label == "" {
		return steamID
	}
	return label + "(" + steamID + ")"
}

func captionsFromCompareAccounts(accounts []models.CompareAccountStatus) map[string]string {
	out := make(map[string]string, len(accounts))
	for _, a := range accounts {
		out[a.SteamID] = formatExportCaption(a.Label, a.SteamID)
	}
	return out
}

func captionOf(captions map[string]string, steamID string) string {
	if c := captions[steamID]; c != "" {
		return c
	}
	return steamID
}
