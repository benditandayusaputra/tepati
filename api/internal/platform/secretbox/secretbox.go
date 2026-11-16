package secretbox

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

const keyBytes = 32

var (
	ErrInvalidKey    = errors.New("secretbox key must be base64 of 32 bytes")
	ErrCannotDecrypt = errors.New("secretbox cannot decrypt")
)

type NonceSource interface {
	Bytes(n int) []byte
}

type Box struct {
	aead   cipher.AEAD
	nonces NonceSource
}

func New(encodedKey string, nonces NonceSource) (Box, error) {
	key, err := base64.StdEncoding.DecodeString(encodedKey)
	if err != nil || len(key) != keyBytes {
		return Box{}, ErrInvalidKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return Box{}, fmt.Errorf("create cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return Box{}, fmt.Errorf("create gcm: %w", err)
	}
	return Box{aead: aead, nonces: nonces}, nil
}

func (b Box) Seal(plain string) []byte {
	nonce := b.nonces.Bytes(b.aead.NonceSize())
	return b.aead.Seal(nonce, nonce, []byte(plain), nil)
}

func (b Box) Open(sealed []byte) (string, error) {
	if len(sealed) < b.aead.NonceSize() {
		return "", ErrCannotDecrypt
	}
	nonce, body := sealed[:b.aead.NonceSize()], sealed[b.aead.NonceSize():]
	plain, err := b.aead.Open(nil, nonce, body, nil)
	if err != nil {
		return "", ErrCannotDecrypt
	}
	return string(plain), nil
}
