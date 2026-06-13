package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"strings"
)

const encryptedValuePrefix = "v1:"

type AESCipher struct {
	gcm cipher.AEAD
}

func NewAESCipher(base64Key string) (*AESCipher, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(base64Key))
	if err != nil {
		return nil, errors.New("CONFIG_ENCRYPTION_KEY must be base64")
	}
	if len(key) != 32 {
		return nil, errors.New("CONFIG_ENCRYPTION_KEY must decode to 32 bytes")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &AESCipher{gcm: gcm}, nil
}

func (c *AESCipher) Encrypt(plaintext string) (string, error) {
	nonce := make([]byte, c.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := c.gcm.Seal(nil, nonce, []byte(plaintext), nil)
	combined := append(nonce, ciphertext...)
	return encryptedValuePrefix + base64.StdEncoding.EncodeToString(combined), nil
}

func (c *AESCipher) Decrypt(value string) (string, error) {
	if !strings.HasPrefix(value, encryptedValuePrefix) {
		return "", errors.New("encrypted config value has invalid prefix")
	}
	raw := strings.TrimPrefix(value, encryptedValuePrefix)
	combined, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return "", err
	}
	nonceSize := c.gcm.NonceSize()
	if len(combined) <= nonceSize {
		return "", errors.New("encrypted config value is too short")
	}
	nonce := combined[:nonceSize]
	ciphertext := combined[nonceSize:]
	plaintext, err := c.gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}
