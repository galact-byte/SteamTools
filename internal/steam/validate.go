package steam

import "regexp"

var steamIDRe = regexp.MustCompile(`^\d{17}$`)

func ValidateSteamID(steamID string) error {
	if !steamIDRe.MatchString(steamID) {
		return ErrInvalidSteamID
	}
	return nil
}
