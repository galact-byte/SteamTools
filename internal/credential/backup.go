package credential

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	BackupKDFIter = 210000
	backupSaltLen = 16
	BackupAlgName = "aes-256-gcm"
	BackupKDFName = "pbkdf2-sha256"
)

func NewBackupSalt() (string, error) {
	salt := make([]byte, backupSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(salt), nil
}

func deriveBackupKey(password, saltB64 string, iter int) ([]byte, error) {
	salt, err := base64.StdEncoding.DecodeString(strings.TrimSpace(saltB64))
	if err != nil || len(salt) < 8 {
		return nil, fmt.Errorf("备份盐值无效")
	}
	if iter < 10000 {
		iter = BackupKDFIter
	}
	return pbkdf2.Key(sha256.New, password, salt, iter, 32)
}

func ProtectWithPassword(plaintext, password, saltB64 string, iter int) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if password == "" {
		return "", fmt.Errorf("请设置备份密码")
	}
	key, err := deriveBackupKey(password, saltB64, iter)
	if err != nil {
		return "", err
	}
	blob, err := aesProtect([]byte(plaintext), key)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(blob), nil
}

func UnprotectWithPassword(encoded, password, saltB64 string, iter int) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if password == "" {
		return "", fmt.Errorf("请输入备份密码")
	}
	key, err := deriveBackupKey(password, saltB64, iter)
	if err != nil {
		return "", err
	}
	blob, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("备份密文无效")
	}
	plain, err := aesUnprotect(blob, key)
	if err != nil {
		return "", fmt.Errorf("备份密码不正确或文件已损坏")
	}
	return string(plain), nil
}
