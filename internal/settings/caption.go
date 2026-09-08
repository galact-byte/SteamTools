package settings

import "strings"

func AccountLabel(cfg Config, steamID string) string {
	steamID = strings.TrimSpace(steamID)
	if steamID == "" {
		return ""
	}
	for _, acc := range cfg.Accounts {
		if acc.SteamID == steamID {
			return strings.TrimSpace(acc.Label)
		}
	}
	return ""
}

func AccountCaption(cfg Config, steamID string) string {
	return FormatAccountCaption(AccountLabel(cfg, steamID), steamID)
}

func FormatAccountCaption(label, steamID string) string {
	steamID = strings.TrimSpace(steamID)
	label = strings.TrimSpace(label)
	if label == "" {
		return steamID
	}
	return label + "(" + steamID + ")"
}
