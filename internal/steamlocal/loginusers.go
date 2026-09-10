// Package steamlocal 读取本地 Steam 客户端在磁盘上留下的静态配置，
// 用于免手工输入地发现本机登录过的账号。
//
// 这里只做只读文件访问，不与 Steam 进程通信、不启动 Steam，
// 因此 Steam 未运行时同样可用 —— 这正是本工具的定位。
package steamlocal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// LocalAccount 是 loginusers.vdf 中记录的一个登录过的账号。
// 该文件不含密码或令牌，只有公开的身份信息。
type LocalAccount struct {
	SteamID64   string `json:"steamId"`
	AccountName string `json:"accountName"`
	PersonaName string `json:"personaName"`
	LastLogin   int64  `json:"lastLogin"`
}

var (
	ErrSteamNotFound     = errors.New("未检测到本机安装的 Steam")
	ErrLoginUsersMissing = errors.New("未找到 Steam 登录记录文件")
	ErrMalformedVDF      = errors.New("Steam 登录记录文件格式无法解析")
)

// LoginUsersPath 返回 loginusers.vdf 的完整路径。
func LoginUsersPath(steamPath string) string {
	return filepath.Join(steamPath, "config", "loginusers.vdf")
}

// ParseLoginUsers 解析 loginusers.vdf 内容，按最近登录时间倒序返回账号。
//
// 该文件格式是 Valve 未文档化的 VDF，因此解析保持宽容：
// 只提取需要的字段，遇到未知键直接忽略；但结构性损坏会明确报错，
// 避免把半个文件当成完整账号列表。
func ParseLoginUsers(data []byte) ([]LocalAccount, error) {
	root, err := parseVDF(string(data))
	if err != nil {
		return nil, err
	}

	// 顶层通常是 "users" { ... }；个别版本可能直接是账号块。
	users := root
	for _, key := range []string{"users", "Users"} {
		if node, ok := root[key].(map[string]any); ok {
			users = node
			break
		}
	}

	out := make([]LocalAccount, 0, len(users))
	for id, raw := range users {
		fields, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if !looksLikeSteamID64(id) {
			continue
		}
		acc := LocalAccount{
			SteamID64:   id,
			AccountName: stringField(fields, "AccountName"),
			PersonaName: stringField(fields, "PersonaName"),
		}
		if ts := stringField(fields, "Timestamp"); ts != "" {
			acc.LastLogin, _ = strconv.ParseInt(ts, 10, 64)
		}
		out = append(out, acc)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].LastLogin != out[j].LastLogin {
			return out[i].LastLogin > out[j].LastLogin
		}
		return out[i].SteamID64 < out[j].SteamID64
	})
	return out, nil
}

// ListAccounts 定位本机 Steam 并读出登录过的账号。
// 任何一步失败都返回可直接展示的错误，调用方应静默降级到手动输入。
func ListAccounts() ([]LocalAccount, error) {
	steamPath, err := InstallPath()
	if err != nil {
		return nil, err
	}
	path := LoginUsersPath(steamPath)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrLoginUsersMissing
		}
		return nil, err
	}
	return ParseLoginUsers(data)
}

func stringField(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	// VDF 键名大小写在不同版本间不稳定
	for k, v := range m {
		if strings.EqualFold(k, key) {
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}

func looksLikeSteamID64(s string) bool {
	if len(s) != 17 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// parseVDF 解析 Valve KeyValues 文本格式，返回嵌套 map。
// 值要么是 string，要么是 map[string]any。
func parseVDF(src string) (map[string]any, error) {
	p := &vdfParser{src: src}
	root := map[string]any{}
	if err := p.parseInto(root, true); err != nil {
		return nil, err
	}
	return root, nil
}

type vdfParser struct {
	src string
	pos int
}

func (p *vdfParser) parseInto(dst map[string]any, topLevel bool) error {
	for {
		p.skipSpace()
		if p.pos >= len(p.src) {
			if topLevel {
				return nil
			}
			return fmt.Errorf("%w: 块未闭合", ErrMalformedVDF)
		}
		if p.src[p.pos] == '}' {
			if topLevel {
				return fmt.Errorf("%w: 多余的 }", ErrMalformedVDF)
			}
			p.pos++
			return nil
		}
		key, err := p.readString()
		if err != nil {
			return err
		}
		p.skipSpace()
		if p.pos >= len(p.src) {
			return fmt.Errorf("%w: 键 %q 缺少值", ErrMalformedVDF, key)
		}
		if p.src[p.pos] == '{' {
			p.pos++
			child := map[string]any{}
			if err := p.parseInto(child, false); err != nil {
				return err
			}
			dst[key] = child
			continue
		}
		value, err := p.readString()
		if err != nil {
			return err
		}
		dst[key] = value
	}
}

func (p *vdfParser) skipSpace() {
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			p.pos++
			continue
		}
		// 行注释
		if c == '/' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '/' {
			for p.pos < len(p.src) && p.src[p.pos] != '\n' {
				p.pos++
			}
			continue
		}
		return
	}
}

func (p *vdfParser) readString() (string, error) {
	if p.pos >= len(p.src) || p.src[p.pos] != '"' {
		return "", fmt.Errorf("%w: 位置 %d 处缺少引号", ErrMalformedVDF, p.pos)
	}
	p.pos++
	var sb strings.Builder
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if c == '\\' && p.pos+1 < len(p.src) {
			next := p.src[p.pos+1]
			switch next {
			case 'n':
				sb.WriteByte('\n')
			case 't':
				sb.WriteByte('\t')
			default:
				sb.WriteByte(next)
			}
			p.pos += 2
			continue
		}
		if c == '"' {
			p.pos++
			return sb.String(), nil
		}
		sb.WriteByte(c)
		p.pos++
	}
	return "", fmt.Errorf("%w: 字符串未闭合", ErrMalformedVDF)
}
