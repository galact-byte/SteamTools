package fx

import (
	"strings"

	"SteamTools/internal/settings"
)

// Steam 已将阿根廷、土耳其商店标价改为美元。
var regionCurrency = map[string]string{
	"CN": "CNY", "HK": "HKD", "TW": "TWD", "MO": "MOP",
	"US": "USD", "CA": "CAD", "MX": "MXN", "BR": "BRL",
	"AR": "USD", "CL": "CLP", "PE": "PEN", "CO": "COP", "UY": "UYU", "CR": "CRC",
	"GB": "GBP", "UK": "GBP",
	"EU": "EUR", "DE": "EUR", "FR": "EUR", "IT": "EUR", "ES": "EUR", "NL": "EUR",
	"BE": "EUR", "AT": "EUR", "IE": "EUR", "PT": "EUR", "FI": "EUR", "GR": "EUR",
	"SK": "EUR", "SI": "EUR", "LT": "EUR", "LV": "EUR", "EE": "EUR", "LU": "EUR",
	"CY": "EUR", "MT": "EUR", "HR": "EUR",
	"RU": "RUB", "UA": "UAH", "KZ": "KZT", "BY": "BYN",
	"TR": "USD", "IN": "INR", "PK": "PKR", "BD": "BDT", "LK": "LKR", "NP": "NPR",
	"JP": "JPY", "KR": "KRW", "AU": "AUD", "NZ": "NZD",
	"SG": "SGD", "MY": "MYR", "ID": "IDR", "TH": "THB", "PH": "PHP", "VN": "VND",
	"ZA": "ZAR", "NG": "NGN", "EG": "EGP", "KE": "KES",
	"AE": "AED", "SA": "SAR", "IL": "ILS", "KW": "KWD", "QA": "QAR", "BH": "BHD",
	"NO": "NOK", "SE": "SEK", "DK": "DKK", "CH": "CHF", "IS": "ISK", "PL": "PLN",
	"CZ": "CZK", "HU": "HUF", "RO": "RON", "BG": "BGN",
}

func CurrencyForRegion(region string) string {
	r := settings.NormalizeRegion(region)
	if c, ok := regionCurrency[r]; ok {
		return c
	}
	return "USD"
}

func NormalizeCurrency(code string) string {
	s := strings.ToUpper(strings.TrimSpace(code))
	if len(s) != 3 {
		return ""
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return ""
		}
	}
	return s
}
