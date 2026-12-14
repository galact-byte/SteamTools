package steam

import "testing"

func TestPartnerNewsImage(t *testing.T) {
	const clan = "103582791457287600"
	const file = "a36076a3695ed30be8c1b890782014f39a3f3a66.jpg"
	const expected = "https://clan.fastly.steamstatic.com/images/27766192/" + file
	for _, tc := range []struct{ id, data, want string }{
		{clan, `{"localized_capsule_image":["28e5afa95161e6e1563ef0b07ea64a5a56184bfc.jpg",null,null,null,null,null,"` + file + `"]}`, expected},
		{clan, `{"localized_capsule_image":["` + file + `"]}`, expected},
		{clan, `{"localized_capsule_image":["../a.jpg"]}`, ""},
		{clan, `bad`, ""},
		{"", `{"localized_capsule_image":["` + file + `"]}`, ""},
	} {
		if got := partnerNewsImage(tc.id, tc.data); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
