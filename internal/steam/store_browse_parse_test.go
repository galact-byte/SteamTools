package steam

import "testing"

func TestParseSteamDisplayCents(t *testing.T) {
	tests := []struct {
		text, currency string
		want           int
	}{
		{"560,00₴", "UAH", 56000},
		{"700,00₴", "UAH", 70000},
		{"1 959,00₴", "UAH", 195900},
		{"2 449,00₴", "UAH", 244900},
		{"1\u00a0959,00₴", "UAH", 195900},
		{"674,00₴", "UAH", 67400},
		{"1 349,00₴", "UAH", 134900},
		{"$19.99", "USD", 1999},
		{"1,959.00", "USD", 195900},
		{"¥ 68", "CNY", 6800},
		{"1.959,00€", "EUR", 195900},
		{"¥1,980", "JPY", 1980},
		{"免费", "UAH", 0},
		{"", "UAH", 0},
	}
	for _, tc := range tests {
		got := parseSteamDisplayCents(tc.text, tc.currency)
		if got != tc.want {
			t.Errorf("parseSteamDisplayCents(%q, %q) = %d, want %d", tc.text, tc.currency, got, tc.want)
		}
	}
}
