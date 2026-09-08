package steam

import "testing"

func TestValidateSteamID(t *testing.T) {
	tests := []struct {
		id    string
		valid bool
	}{
		{"76561198000000000", true},
		{"7656119800000000", false},
		{"765611980000000000", false},
		{"76561198abc000000", false},
		{"", false},
	}
	for _, tc := range tests {
		err := ValidateSteamID(tc.id)
		if tc.valid && err != nil {
			t.Errorf("%q should be valid: %v", tc.id, err)
		}
		if !tc.valid && err == nil {
			t.Errorf("%q should be invalid", tc.id)
		}
	}
}
