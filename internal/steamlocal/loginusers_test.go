package steamlocal

import (
	"errors"
	"testing"
)

// 取自真实的 loginusers.vdf（已替换为示例值），保留 Steam 实际使用的
// 制表符缩进、中文昵称和字段顺序。
const sampleVDF = `"users"
{
	"76561199210813937"
	{
		"AccountName"		"galactrpg"
		"PersonaName"		"旧味清欢"
		"RememberPassword"		"1"
		"WantsOfflineMode"		"0"
		"SkipOfflineModeWarning"		"0"
		"AutoLogin"		"1"
		"Timestamp"		"1788878440"
	}
	"76561199542783404"
	{
		"AccountName"		"bsisgreat"
		"PersonaName"		"曲终人未散"
		"RememberPassword"		"1"
		"AutoLogin"		"0"
		"Timestamp"		"1788999999"
	}
	"76561199319733564"
	{
		"AccountName"		"me8fw3dz2ky4"
		"PersonaName"		"Pleasure"
		"Timestamp"		"1788000000"
	}
}
`

func TestParseLoginUsersReadsAllAccounts(t *testing.T) {
	got, err := ParseLoginUsers([]byte(sampleVDF))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("应解析出 3 个账号，got %d", len(got))
	}
}

func TestParseLoginUsersSortsByLastLoginDesc(t *testing.T) {
	got, err := ParseLoginUsers([]byte(sampleVDF))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	want := []string{"76561199542783404", "76561199210813937", "76561199319733564"}
	for i, id := range want {
		if got[i].SteamID64 != id {
			t.Errorf("第 %d 个应为 %s，got %s", i, id, got[i].SteamID64)
		}
	}
}

func TestParseLoginUsersKeepsChinesePersonaName(t *testing.T) {
	got, err := ParseLoginUsers([]byte(sampleVDF))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	byID := map[string]LocalAccount{}
	for _, a := range got {
		byID[a.SteamID64] = a
	}
	acc := byID["76561199210813937"]
	if acc.PersonaName != "旧味清欢" {
		t.Errorf("中文昵称解析错误，got %q", acc.PersonaName)
	}
	if acc.AccountName != "galactrpg" {
		t.Errorf("登录名解析错误，got %q", acc.AccountName)
	}
	if acc.LastLogin != 1788878440 {
		t.Errorf("登录时间解析错误，got %d", acc.LastLogin)
	}
}

func TestParseLoginUsersEmptyFileYieldsNoAccounts(t *testing.T) {
	got, err := ParseLoginUsers([]byte(""))
	if err != nil {
		t.Fatalf("空文件不应报错: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("空文件应返回空列表，got %d", len(got))
	}
}

func TestParseLoginUsersEmptyUsersBlock(t *testing.T) {
	got, err := ParseLoginUsers([]byte("\"users\"\n{\n}\n"))
	if err != nil {
		t.Fatalf("空 users 块不应报错: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("应返回空列表，got %d", len(got))
	}
}

func TestParseLoginUsersRejectsUnclosedBlock(t *testing.T) {
	broken := "\"users\"\n{\n\t\"76561199210813937\"\n\t{\n\t\t\"AccountName\"\t\"x\"\n"
	if _, err := ParseLoginUsers([]byte(broken)); !errors.Is(err, ErrMalformedVDF) {
		t.Errorf("结构损坏时应返回 ErrMalformedVDF，got %v", err)
	}
}

func TestParseLoginUsersRejectsUnclosedString(t *testing.T) {
	broken := "\"users\"\n{\n\t\"7656119921081393"
	if _, err := ParseLoginUsers([]byte(broken)); !errors.Is(err, ErrMalformedVDF) {
		t.Errorf("字符串未闭合时应返回 ErrMalformedVDF，got %v", err)
	}
}

// 非 SteamID64 的键（例如未来新增的配置块）不应被当成账号。
func TestParseLoginUsersIgnoresNonAccountKeys(t *testing.T) {
	src := `"users"
{
	"ConfigVersion"		"3"
	"76561199210813937"
	{
		"AccountName"		"a"
		"Timestamp"		"1"
	}
	"notasteamid"
	{
		"AccountName"		"b"
	}
}
`
	got, err := ParseLoginUsers([]byte(src))
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if len(got) != 1 || got[0].SteamID64 != "76561199210813937" {
		t.Errorf("应只识别合法 SteamID64，got %+v", got)
	}
}

func TestParseLoginUsersHandlesComments(t *testing.T) {
	src := `// Steam 自动生成
"users"
{
	"76561199210813937"
	{
		"AccountName"		"a"	// 行尾注释
		"Timestamp"		"5"
	}
}
`
	got, err := ParseLoginUsers([]byte(src))
	if err != nil {
		t.Fatalf("注释不应导致解析失败: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("应解析出 1 个账号，got %d", len(got))
	}
}

func TestLoginUsersPathJoinsConfigDir(t *testing.T) {
	got := LoginUsersPath(`F:\steam`)
	want := `F:\steam\config\loginusers.vdf`
	if got != want {
		t.Errorf("路径拼接错误，got %q want %q", got, want)
	}
}
