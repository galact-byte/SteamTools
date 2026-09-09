package steam

import (
	"encoding/json"
	"strings"
	"testing"

	"SteamTools/internal/models"
)

func TestDlsiteBucket(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"RJ01234567", "RJ01235000"},
		{"RJ01379611", "RJ01380000"},
		{"rj01234567", "RJ01235000"},
	}
	for _, tc := range tests {
		if got := dlsiteBucket(tc.in); got != tc.want {
			t.Errorf("dlsiteBucket(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDlsiteParseWorkNos(t *testing.T) {
	got := dlsiteParseWorkNos("rj01234567, VJ123456; BJ000001 无效")
	if len(got) != 3 || got[0] != "RJ01234567" || got[1] != "VJ123456" || got[2] != "BJ000001" {
		t.Fatalf("parse work nos: %#v", got)
	}
}

func TestParseDlsiteListHTML(t *testing.T) {
	body := `
<li class="search_result_img_box_inner" data-list_item_product_id="RJ01234567">
  <dl>
    <dt class="search_img">
      <a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01234567.html">
        <img alt="夜のボイス" src="//img.dlsite.jp/resize/images2/work/doujin/RJ01235000/RJ01234567_img_main_240x240.jpg" />
      </a>
    </dt>
    <dd class="work_name"><a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01234567.html">夜のボイス</a></dd>
    <dd class="maker_name"><a href="https://www.dlsite.com/maniax/circle/profile/=/maker_id/RG38133.html">某社团</a></dd>
  </dl>
</li>
<li class="search_result_img_box_inner" data-list_item_product_id="RJ01379611">
  <a href="https://www.dlsite.com/maniax/work/=/product_id/RJ01379611.html" title="第二作"></a>
</li>`
	items := parseDlsiteListHTML(body, "maniax")
	if len(items) != 2 {
		t.Fatalf("len=%d", len(items))
	}
	if items[0].WorkNo != "RJ01234567" || !strings.Contains(items[0].Name, "ボイス") {
		t.Fatalf("first: %+v", items[0])
	}
	if items[0].MakerID != "RG38133" || items[0].Maker != "某社团" {
		t.Fatalf("maker: %+v", items[0])
	}
	if items[1].WorkNo != "RJ01379611" {
		t.Fatalf("second: %+v", items[1])
	}
	if !strings.Contains(items[0].Image, "RJ01235000") {
		t.Fatalf("cover: %s", items[0].Image)
	}
}

func TestMergeDlsiteAjax(t *testing.T) {
	raw := json.RawMessage(`{
		"work_name": "标题",
		"maker_name": "Circle",
		"maker_id": "RG1",
		"price": 1100,
		"official_price": 2200,
		"discount_rate": 50,
		"is_sale": true,
		"rate_average_2dp": 4.5,
		"dl_count": "12,345",
		"age_category": 3,
		"work_type_string": "ボイス・ASMR",
		"regist_date": "2024-01-02 00:00:00",
		"site_id": "maniax"
	}`)
	got := mergeDlsiteAjax(models.DlsiteItem{WorkNo: "RJ01234567"}, raw)
	if got.Name != "标题" || got.Price != "¥1,100" || got.Original != "¥2,200" || got.Discount != "-50%" {
		t.Fatalf("price fields: %+v", got)
	}
	if got.Rating != "4.5" || got.DLCount != "12,345" || got.Age != "18禁" || !got.OnSale {
		t.Fatalf("meta: %+v", got)
	}
}

func TestParseDlsiteProductJSON(t *testing.T) {
	raw := []byte(`[{
		"workno": "RJ01234567",
		"work_name": "详细标题",
		"maker_name": "Circle",
		"maker_id": "RG38133",
		"site_id": "maniax",
		"intro_s": "<p>简介一段</p>",
		"genres": [{"name": "ASMR"}, {"name": "癒やし"}],
		"creators": {"voice_by": [{"name": "CV子"}], "illust_by": [{"name": "画师"}]},
		"image_main": {"url": "//img.dlsite.jp/modpub/images2/work/doujin/RJ01235000/RJ01234567_img_main.jpg"}
	}]`)
	got, ok := parseDlsiteProductJSON(raw, "maniax", "RJ01234567")
	if !ok || got.Name != "详细标题" || got.MakerID != "RG38133" {
		t.Fatalf("product: %+v ok=%v", got, ok)
	}
	if got.Intro != "简介一段" {
		t.Fatalf("intro: %q", got.Intro)
	}
	if len(got.Genres) != 2 || got.VoiceBy[0] != "CV子" {
		t.Fatalf("lists: %+v", got)
	}
	if !strings.HasPrefix(got.Image, "https://") {
		t.Fatalf("image: %s", got.Image)
	}
}
