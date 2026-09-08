package credential

import (
	"encoding/base64"
	"fmt"
)

func Protect(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	blob, err := protectBytes([]byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(blob), nil
}

func Unprotect(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	blob, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("凭据解码失败: %w", err)
	}
	plain, err := unprotectBytes(blob)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
