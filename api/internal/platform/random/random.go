package random

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

const tokenBytes = 32

type Source struct{}

func (s Source) NewToken() string {
	return base64.RawURLEncoding.EncodeToString(s.Bytes(tokenBytes))
}

func (Source) Bytes(n int) []byte {
	buffer := make([]byte, n)
	if _, err := rand.Read(buffer); err != nil {
		panic(fmt.Sprintf("crypto/rand never fails since Go 1.24: %v", err))
	}
	return buffer
}
