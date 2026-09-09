package steam

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"SteamTools/internal/settings"
)

const (
	pyHost     = "https://steampy.com"
	pyKeyHot   = pyHost + "/xboot/steamGame/keyHot"
	pyByName   = pyHost + "/xboot/steamGame/keyByName"
	pyGetOne   = pyHost + "/xboot/steamGame/getOne"
	pyListSale = pyHost + "/xboot/steamKeySale/listSale"
)

func safeHTTPURL(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return ""
	}
	return u.String()
}

func safeSteamStoreURL(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || u.Scheme != "https" {
		return ""
	}
	host := strings.ToLower(u.Host)
	if host != "store.steampowered.com" && !strings.HasSuffix(host, ".steampowered.com") {
		return ""
	}
	return u.String()
}

func safePyGameID(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 8 || len(s) > 32 {
		return ""
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return s
}

func clipPyName(s string) string {
	s = strings.TrimSpace(s)
	r := []rune(s)
	if len(r) > 80 {
		return string(r[:80])
	}
	return s
}

func pyPage(page int) int {
	if page < 1 {
		return 1
	}
	if page > 2000 {
		return 2000
	}
	return page
}

func dropLegacyPyListCache() {
	_ = os.Remove(filepath.Join(settings.ConfigDir(), "steampy_list.json"))
}

func (c *Client) pyGET(rawURL string, params url.Values) ([]byte, error) {
	tok, err := settings.LoadSteamPyToken()
	if err != nil || tok == "" {
		return nil, ErrSteamPyNoToken
	}
	return c.pyGETToken(rawURL, params, tok)
}

func (c *Client) pyGETToken(rawURL string, params url.Values, tok string) ([]byte, error) {
	if strings.TrimSpace(tok) == "" {
		return nil, ErrSteamPyNoToken
	}
	dropLegacyPyListCache()
	waitBrowseKind("steampy")
	h := http.Header{}
	h.Set("accesstoken", tok)
	h.Set("Accept", "application/json")
	body, status, err := c.getJSONExtra(nil, rawURL, params, storeBrowserUA, true, h)
	if err != nil {
		return nil, ErrSteamPyUnavailable
	}
	if status == 401 || status == 403 {
		return nil, ErrSteamPyAuth
	}
	if err := checkHTTPStatus(status); err != nil {
		return nil, ErrSteamPyUnavailable
	}
	return body, nil
}

func (c *Client) pyCall(rawURL string, params url.Values) (pyEnvelope, error) {
	body, err := c.pyGET(rawURL, params)
	if err != nil {
		return pyEnvelope{}, err
	}
	env, err := parsePyEnvelope(body)
	if err != nil {
		return env, err
	}
	return env, pyEnvelopeErr(env)
}

func pyListParams(page, size int, sort, order, name string) url.Values {
	if page < 1 {
		page = 1
	}
	if page > 2000 {
		page = 2000
	}
	if size < 1 || size > 30 {
		size = 30
	}
	p := url.Values{}
	p.Set("pageNumber", strconv.Itoa(page))
	p.Set("pageSize", strconv.Itoa(size))
	p.Set("sort", sort)
	p.Set("order", order)
	p.Set("startDate", "")
	p.Set("endDate", "")
	if name = clipPyName(name); name != "" {
		p.Set("gameName", name)
		p.Set("gameUrl", "")
	}
	return p
}
