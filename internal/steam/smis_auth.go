package steam

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"strconv"
	"time"
)

const smisAESKey = "CMDDTYDF&WY196KJ"
const smisAuth2 = "3d4b7647-283e-5f5b-8c1c-65ff8b166e97"

func smisAuthHeader() (string, error) {
	key := []byte(smisAESKey)
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	plain := pkcs7Pad([]byte(strconv.FormatInt(time.Now().UnixMilli(), 10)), aes.BlockSize)
	out := make([]byte, len(plain))
	cipher.NewCBCEncrypter(block, key).CryptBlocks(out, plain)
	return base64.StdEncoding.EncodeToString(out), nil
}

func pkcs7Pad(b []byte, size int) []byte {
	n := size - len(b)%size
	if n == 0 {
		n = size
	}
	return append(b, bytes.Repeat([]byte{byte(n)}, n)...)
}
