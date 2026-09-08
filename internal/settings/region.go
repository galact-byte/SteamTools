package settings

import "strings"

func NormalizeRegion(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != 2 {
		return "CN"
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return "CN"
		}
	}
	return s
}

func StoreCC(region string) string {
	r := NormalizeRegion(region)
	if r == "EU" {
		return "DE"
	}
	return r
}
