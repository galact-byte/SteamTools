package steam

import (
	"encoding/json"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

const (
	dlsiteOrigin = "https://www.dlsite.com"
	dlsiteImgCDN = "https://img.dlsite.jp"
)

var (
	dlsiteWorkNoRe    = regexp.MustCompile(`(?i)\b((?:RJ|RE|VJ|VE|BJ)\d{6,})\b`)
	dlsiteProductIDRe = regexp.MustCompile(`(?i)(?:product_id/|product_id=|data-list_item_product_id="|data-product[_-]?id="|workno=)((?:RJ|RE|VJ|VE|BJ)\d{6,})`)
	dlsiteWorkLinkRe  = regexp.MustCompile(`(?i)product_id/((?:RJ|RE|VJ|VE|BJ)\d{6,})\.html`)
	dlsiteMakerIDRe   = regexp.MustCompile(`(?i)maker_id/([A-Z]{2}\d+)\.html`)
	dlsiteMakerNameRe = regexp.MustCompile(`(?is)maker_id/[A-Z]{2}\d+\.html[^>]*>([^<]+)`)
	dlsiteWorkNameRe  = regexp.MustCompile(`(?is)(?:class="work_name"[^>]*>[\s\S]{0,400}?|alt=")([^"<]{1,200})`)
	dlsiteTitleAttrRe = regexp.MustCompile(`(?i)\btitle="([^"]+)"`)
	dlsiteAltRe       = regexp.MustCompile(`(?i)\balt="([^"]+)"`)
	dlsitePageRe      = regexp.MustCompile(`(?i)(?:/page/|page_no=)(\d+)`)
	dlsiteTagRe       = regexp.MustCompile(`(?s)<[^>]+>`)
)

func dlsiteSite(site string) string {
	switch strings.ToLower(strings.TrimSpace(site)) {
	case "home", "books", "soft", "pro", "girls", "appx":
		return strings.ToLower(strings.TrimSpace(site))
	default:
		return "maniax"
	}
}

func dlsiteKind(kind string) string {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "ranking":
		return "ranking"
	case "search":
		return "search"
	case "circle":
		return "circle"
	case "lookup":
		return "lookup"
	default:
		return "new"
	}
}

func dlsiteOrder(order string) string {
	switch strings.ToLower(strings.TrimSpace(order)) {
	case "dl_d", "rate", "price":
		return strings.ToLower(strings.TrimSpace(order))
	default:
		return "release"
	}
}

func dlsiteRankTerm(term string) string {
	switch strings.ToLower(strings.TrimSpace(term)) {
	case "day", "month", "total", "year":
		return strings.ToLower(strings.TrimSpace(term))
	default:
		return "week"
	}
}

func dlsitePage(n int) int {
	if n < 1 {
		return 1
	}
	return n
}

func dlsiteNormWorkNo(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	m := dlsiteWorkNoRe.FindStringSubmatch(s)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}

func dlsiteParseWorkNos(s string) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, part := range strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == ';' || r == '、'
	}) {
		id := dlsiteNormWorkNo(part)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func dlsitePrefix(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if len(workno) < 2 {
		return ""
	}
	return workno[:2]
}

func dlsiteSitesFor(workno string) []string {
	switch dlsitePrefix(workno) {
	case "VJ", "VE":
		return []string{"pro"}
	case "BJ":
		return []string{"books"}
	default:
		return []string{"maniax", "home"}
	}
}

func dlsiteImageDir(workno string) string {
	switch dlsitePrefix(workno) {
	case "BJ":
		return "books"
	case "VJ", "VE":
		return "professional"
	default:
		return "doujin"
	}
}

func dlsiteBucket(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if len(workno) < 8 {
		return workno
	}
	prefix, digits := workno[:2], workno[2:]
	n, err := strconv.Atoi(digits)
	if err != nil || n <= 0 {
		return workno
	}
	bucket := ((n-1)/1000 + 1) * 1000
	return prefix + fmt.Sprintf("%0*d", len(digits), bucket)
}

func dlsiteCoverURL(workno string) string {
	workno = dlsiteNormWorkNo(workno)
	if workno == "" {
		return ""
	}
	return fmt.Sprintf("%s/resize/images2/work/%s/%s/%s_img_main_240x240.jpg", dlsiteImgCDN, dlsiteImageDir(workno), dlsiteBucket(workno), workno)
}

func dlsiteWorkURL(site, workno string) string {
	site, workno = dlsiteSite(site), dlsiteNormWorkNo(workno)
	if workno == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s/work/=/product_id/%s.html", dlsiteOrigin, site, workno)
}

func dlsiteAbsURL(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	if strings.HasPrefix(s, "/") {
		return dlsiteImgCDN + s
	}
	return s
}

func dlsiteListURL(q models.DlsiteListQuery) string {
	site := dlsiteSite(q.Site)
	page := dlsitePage(q.Page)
	switch dlsiteKind(q.Kind) {
	case "ranking":
		return fmt.Sprintf("%s/%s/ranking/%s", dlsiteOrigin, site, dlsiteRankTerm(q.Term))
	case "search":
		kw := url.PathEscape(strings.TrimSpace(q.Term))
		return fmt.Sprintf("%s/%s/fsr/=/keyword/%s/order/%s/page/%d", dlsiteOrigin, site, kw, dlsiteOrder(q.Order), page)
	case "circle":
		id := strings.ToUpper(strings.TrimSpace(q.Term))
		if page <= 1 {
			return fmt.Sprintf("%s/%s/circle/profile/=/maker_id/%s.html", dlsiteOrigin, site, id)
		}
		return fmt.Sprintf("%s/%s/circle/profile/=/maker_id/%s/page/%d", dlsiteOrigin, site, id, page)
	default:
		if page <= 1 {
			return fmt.Sprintf("%s/%s/new", dlsiteOrigin, site)
		}
		return fmt.Sprintf("%s/%s/new/=/page/%d", dlsiteOrigin, site, page)
	}
}

func dlsiteSearchFallbackURL(q models.DlsiteListQuery) string {
	kw := url.PathEscape(strings.TrimSpace(q.Term))
	return fmt.Sprintf("%s/%s/fsr/=/language/jp/keyword/%s/order/%s/per_page/30/page/%d",
		dlsiteOrigin, dlsiteSite(q.Site), kw, dlsiteOrder(q.Order), dlsitePage(q.Page))
}

func dlsiteMaxPage(body string) int {
	max := 1
	for _, m := range dlsitePageRe.FindAllStringSubmatch(body, -1) {
		n, _ := strconv.Atoi(m[1])
		if n > max {
			max = n
		}
	}
	return max
}

func parseDlsiteListHTML(body, site string) []models.DlsiteItem {
	ids := parseDlsiteWorkIDs(body)
	out := make([]models.DlsiteItem, 0, len(ids))
	seen := map[string]bool{}
	for i, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		item := dlsiteHTMLMeta(body, id, site)
		item.Rank = i + 1
		out = append(out, item)
	}
	return out
}

func parseDlsiteWorkIDs(body string) []string {
	matches := dlsiteProductIDRe.FindAllStringSubmatch(body, -1)
	if len(matches) == 0 {
		matches = dlsiteWorkLinkRe.FindAllStringSubmatch(body, -1)
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		id := dlsiteNormWorkNo(m[1])
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}

func dlsiteHTMLMeta(body, workno, site string) models.DlsiteItem {
	item := models.DlsiteItem{
		WorkNo: workno,
		URL:    dlsiteWorkURL(site, workno),
		Image:  dlsiteCoverURL(workno),
		Site:   site,
	}
	chunk := dlsiteWindow(body, workno)
	item.Name = firstNonEmpty(
		dlsitePlain(hikariFirst(dlsiteAltRe, chunk)),
		dlsitePlain(hikariFirst(dlsiteTitleAttrRe, chunk)),
		dlsitePlain(hikariFirst(dlsiteWorkNameRe, chunk)),
	)
	item.MakerID = strings.ToUpper(strings.TrimSpace(hikariFirst(dlsiteMakerIDRe, chunk)))
	item.Maker = dlsitePlain(hikariFirst(dlsiteMakerNameRe, chunk))
	return item
}

func dlsiteWindow(body, workno string) string {
	up := strings.ToUpper(body)
	idx := strings.Index(up, workno)
	if idx < 0 {
		return body
	}
	start := idx - 400
	if start < 0 {
		start = 0
	}
	end := idx + 2200
	if end > len(body) {
		end = len(body)
	}
	return body[start:end]
}

func dlsitePlain(s string) string {
	s = html.UnescapeString(dlsiteTagRe.ReplaceAllString(s, " "))
	s = strings.Join(strings.Fields(s), " ")
	return strings.TrimSpace(s)
}

func dlsiteFormatJPY(n int) string {
	if n <= 0 {
		return ""
	}
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	return "¥" + b.String()
}

func dlsiteJSONText(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(raw, &n) == nil {
		return strings.TrimSpace(n.String())
	}
	return strings.Trim(string(raw), `"' `)
}

func dlsiteJSONInt(raw json.RawMessage) int {
	s := strings.ReplaceAll(dlsiteJSONText(raw), ",", "")
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

func dlsiteJSONFloat(raw json.RawMessage) float64 {
	s := strings.ReplaceAll(dlsiteJSONText(raw), ",", "")
	f, _ := strconv.ParseFloat(s, 64)
	return f
}

func dlsiteJSONBool(raw json.RawMessage) bool {
	s := strings.ToLower(dlsiteJSONText(raw))
	return s == "1" || s == "true" || s == "yes"
}

func dlsiteAgeLabel(n int) string {
	switch n {
	case 1:
		return "全年龄"
	case 2:
		return "R15"
	case 3:
		return "18禁"
	default:
		return ""
	}
}

func dlsiteRatingText(v float64) string {
	if v <= 0 {
		return ""
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
}

func mergeDlsiteAjax(item models.DlsiteItem, raw json.RawMessage) models.DlsiteItem {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return item
	}
	get := func(keys ...string) json.RawMessage {
		for _, k := range keys {
			if v, ok := m[k]; ok {
				return v
			}
		}
		return nil
	}
	item.Name = firstNonEmpty(dlsiteJSONText(get("work_name")), item.Name)
	item.Maker = firstNonEmpty(dlsiteJSONText(get("maker_name")), item.Maker)
	item.MakerID = firstNonEmpty(strings.ToUpper(dlsiteJSONText(get("maker_id"))), item.MakerID)
	item.WorkType = firstNonEmpty(dlsiteJSONText(get("work_type_string")), dlsiteJSONText(get("work_type")), item.WorkType)
	item.Release = firstNonEmpty(strings.TrimSpace(strings.Replace(dlsiteJSONText(get("regist_date")), " 00:00:00", "", 1)), item.Release)
	if img := dlsiteAbsURL(dlsiteJSONText(get("work_image"))); img != "" {
		item.Image = img
	}
	if item.Image == "" {
		item.Image = dlsiteCoverURL(item.WorkNo)
	}
	price := dlsiteJSONInt(get("price"))
	official := dlsiteJSONInt(get("official_price"))
	item.Price = dlsiteFormatJPY(price)
	if official > price && price > 0 {
		item.Original = dlsiteFormatJPY(official)
	}
	disc := dlsiteJSONInt(get("discount_rate"))
	if disc > 0 {
		item.Discount = fmt.Sprintf("-%d%%", disc)
	}
	item.OnSale = dlsiteJSONBool(get("is_sale")) || dlsiteJSONBool(get("on_sale")) || disc > 0
	if rate := dlsiteJSONFloat(get("rate_average_2dp", "rate_average")); rate > 0 {
		item.Rating = dlsiteRatingText(rate)
	}
	if dl := dlsiteJSONText(get("dl_count")); dl != "" && dl != "0" {
		item.DLCount = dl
	}
	if age := dlsiteJSONInt(get("age_category")); age > 0 {
		item.Age = dlsiteAgeLabel(age)
	}
	if sid := dlsiteJSONText(get("site_id")); sid != "" {
		item.Site = dlsiteSite(sid)
		item.URL = dlsiteWorkURL(item.Site, item.WorkNo)
	}
	if item.Price == "" && price == 0 && official == 0 {
		item.Price = "免费"
	}
	return item
}

func dlsiteGuessPages(kind string, page, count, parsed int) int {
	if parsed > page {
		return parsed
	}
	full := 30
	if kind == "ranking" {
		full = 100
	}
	if count >= full {
		return page + 1
	}
	if page < 1 {
		return 1
	}
	return page
}
