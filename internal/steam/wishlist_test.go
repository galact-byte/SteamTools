package steam

import (
	"strings"
	"testing"

	"SteamTools/internal/models"
)

func TestApplyWishlistDetailCopiesFailClass(t *testing.T) {
	item := models.WishlistItem{AppID: 10, Name: "Demo"}
	applyWishlistDetail(&item, models.AppDetailItem{
		AppID:       10,
		Name:        "Demo",
		PriceFailed: true,
		Unsupported: true,
		FailKind:    FailKindRegion,
		FailReason:  FailReasonRegion,
	})
	if !item.PriceFailed || !item.Unsupported {
		t.Fatalf("want failed+unsupported, got %+v", item)
	}
	if item.FailKind != FailKindRegion || item.FailReason != FailReasonRegion {
		t.Fatalf("fail class not copied: %+v", item)
	}
}

func TestKeepNetworkWarn(t *testing.T) {
	got := keepNetworkWarn("网络异常，已完成部分已保存；补全完成：成功1个，区域限制0个，无数据0个")
	if !strings.Contains(got, "网络") {
		t.Fatalf("want network alert, got %q", got)
	}
	if keepNetworkWarn("补全完成：成功1个，区域限制0个，无数据0个") != "" {
		t.Fatal("summary should not be treated as network warn")
	}
}
