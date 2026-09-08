//go:build !windows

package credential

func protectBytes(data []byte) ([]byte, error) {
	key, err := loadOrCreateKey()
	if err != nil {
		return nil, err
	}
	return aesProtect(data, key)
}

func unprotectBytes(data []byte) ([]byte, error) {
	key, err := loadOrCreateKey()
	if err != nil {
		return nil, err
	}
	return aesUnprotect(data, key)
}
