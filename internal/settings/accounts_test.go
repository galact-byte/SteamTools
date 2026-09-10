package settings

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// withTempConfig 把包级配置路径重定向到临时目录，避免测试污染真实用户配置。
func withTempConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	oldConfig, oldLegacy := configPath, legacyPath
	configPath = filepath.Join(dir, "accounts.json")
	legacyPath = filepath.Join(dir, "settings.json")
	t.Cleanup(func() {
		configPath, legacyPath = oldConfig, oldLegacy
	})
}

func mustProtect(t *testing.T, plain string) string {
	t.Helper()
	acc := Account{}
	if err := SetWebKey(&acc, plain); err != nil {
		t.Fatalf("SetWebKey(%q) 失败: %v", plain, err)
	}
	return acc.WebKeyCipher
}

func TestResolveWebKeyPrefersAccountKey(t *testing.T) {
	withTempConfig(t)
	c := Config{Version: 1, GlobalWebKeyCipher: mustProtect(t, "GLOBAL")}
	acc := Account{ID: "a", WebKeyCipher: mustProtect(t, "ACCOUNT")}

	got, err := ResolveWebKey(c, acc)
	if err != nil {
		t.Fatalf("ResolveWebKey 返回错误: %v", err)
	}
	if got != "ACCOUNT" {
		t.Errorf("账号级 key 应优先，got %q want %q", got, "ACCOUNT")
	}
}

func TestResolveWebKeyFallsBackToGlobal(t *testing.T) {
	withTempConfig(t)
	c := Config{Version: 1, GlobalWebKeyCipher: mustProtect(t, "GLOBAL")}
	acc := Account{ID: "a"} // 账号自身无 key

	got, err := ResolveWebKey(c, acc)
	if err != nil {
		t.Fatalf("ResolveWebKey 返回错误: %v", err)
	}
	if got != "GLOBAL" {
		t.Errorf("应回落到全局 key，got %q want %q", got, "GLOBAL")
	}
}

func TestResolveWebKeyErrorsWhenBothMissing(t *testing.T) {
	withTempConfig(t)
	c := Config{Version: 1}
	acc := Account{ID: "a"}

	if _, err := ResolveWebKey(c, acc); !errors.Is(err, ErrNoWebKey) {
		t.Errorf("两者都缺失时应返回 ErrNoWebKey，got %v", err)
	}
}

func TestSetAndReadGlobalWebKey(t *testing.T) {
	withTempConfig(t)
	c := Config{Version: 1}

	if err := SetGlobalWebKey(&c, "  MYKEY  "); err != nil {
		t.Fatalf("SetGlobalWebKey 失败: %v", err)
	}
	got, err := GlobalWebKey(c)
	if err != nil {
		t.Fatalf("GlobalWebKey 失败: %v", err)
	}
	if got != "MYKEY" {
		t.Errorf("全局 key 应去除首尾空白，got %q want %q", got, "MYKEY")
	}
}

func TestSetGlobalWebKeyEmptyClears(t *testing.T) {
	withTempConfig(t)
	c := Config{Version: 1, GlobalWebKeyCipher: mustProtect(t, "OLD")}

	if err := SetGlobalWebKey(&c, "   "); err != nil {
		t.Fatalf("SetGlobalWebKey 清空失败: %v", err)
	}
	if c.GlobalWebKeyCipher != "" {
		t.Errorf("传入空串应清空全局 key，got %q", c.GlobalWebKeyCipher)
	}
}

// 升级场景：旧配置里 key 只存在于账号级，加载后应自动提升为全局，
// 使得新增账号无需再填 key，同时原账号的 key 保持不变。
func TestLoadPromotesAccountKeyToGlobal(t *testing.T) {
	withTempConfig(t)
	cipher := mustProtect(t, "LEGACYKEY")
	seed := Config{
		Version:         1,
		ActiveAccountID: "a2",
		Accounts: []Account{
			{ID: "a1", SteamID: "1", Label: "无 key 账号"},
			{ID: "a2", SteamID: "2", Label: "有 key 账号", WebKeyCipher: cipher},
		},
	}
	if err := Save(seed); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if got.GlobalWebKeyCipher == "" {
		t.Fatal("升级后应把已有账号的 key 提升为全局 key")
	}
	globalKey, err := GlobalWebKey(got)
	if err != nil {
		t.Fatalf("GlobalWebKey 失败: %v", err)
	}
	if globalKey != "LEGACYKEY" {
		t.Errorf("提升的全局 key 不正确，got %q want %q", globalKey, "LEGACYKEY")
	}
	if got.Accounts[1].WebKeyCipher != cipher {
		t.Error("提升全局 key 不应改动账号自身的 key")
	}

	// 原本没有 key 的账号现在也能解析出可用 key
	resolved, err := ResolveWebKey(got, got.Accounts[0])
	if err != nil {
		t.Fatalf("无 key 账号应能回落到全局 key: %v", err)
	}
	if resolved != "LEGACYKEY" {
		t.Errorf("回落结果不正确，got %q", resolved)
	}
}

func TestLoadKeepsExistingGlobalKey(t *testing.T) {
	withTempConfig(t)
	seed := Config{
		Version:            1,
		GlobalWebKeyCipher: mustProtect(t, "EXISTING"),
		Accounts:           []Account{{ID: "a1", WebKeyCipher: mustProtect(t, "ACCOUNT")}},
	}
	if err := Save(seed); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	key, err := GlobalWebKey(got)
	if err != nil {
		t.Fatalf("GlobalWebKey 失败: %v", err)
	}
	if key != "EXISTING" {
		t.Errorf("已有全局 key 不应被账号级 key 覆盖，got %q", key)
	}
}

func TestLoadWithoutAnyKeyLeavesGlobalEmpty(t *testing.T) {
	withTempConfig(t)
	seed := Config{Version: 1, Accounts: []Account{{ID: "a1", SteamID: "1"}}}
	if err := Save(seed); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	got, err := Load()
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if got.GlobalWebKeyCipher != "" {
		t.Errorf("没有任何 key 时不应凭空生成全局 key，got %q", got.GlobalWebKeyCipher)
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("配置文件应存在: %v", err)
	}
}
