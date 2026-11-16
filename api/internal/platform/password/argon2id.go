package password

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	saltBytes   = 16
	maxKeyBytes = 64
)

type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	KeyBytes    uint32
}

var CurrentParams = Params{MemoryKiB: 19456, Iterations: 2, Parallelism: 1, KeyBytes: 32}

var ErrMalformedHash = errors.New("malformed argon2id hash")

type SaltSource interface {
	Bytes(n int) []byte
}

type Hasher struct {
	pepper []byte
	salts  SaltSource
	params Params
}

func NewHasher(pepper []byte, salts SaltSource) Hasher {
	return Hasher{pepper: pepper, salts: salts, params: CurrentParams}
}

func (h Hasher) Hash(plain string) string {
	salt := h.salts.Bytes(saltBytes)
	key := h.derive(plain, salt, h.params)
	return encode(h.params, salt, key)
}

func (h Hasher) Verify(plain, encoded string) (isMatch bool, needsRehash bool, err error) {
	params, salt, key, err := decode(encoded)
	if err != nil {
		return false, false, err
	}
	candidate := h.derive(plain, salt, params)
	isMatch = subtle.ConstantTimeCompare(candidate, key) == 1
	return isMatch, isMatch && params != h.params, nil
}

func (h Hasher) derive(plain string, salt []byte, params Params) []byte {
	mac := hmac.New(sha256.New, h.pepper)
	mac.Write([]byte(plain))
	return argon2.IDKey(mac.Sum(nil), salt, params.Iterations, params.MemoryKiB, params.Parallelism, params.KeyBytes)
}

func encode(params Params, salt, key []byte) string {
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, params.MemoryKiB, params.Iterations, params.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(key))
}

func decode(encoded string) (Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id" || parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return Params{}, nil, nil, ErrMalformedHash
	}
	var params Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.MemoryKiB, &params.Iterations, &params.Parallelism); err != nil {
		return Params{}, nil, nil, fmt.Errorf("%w: %w", ErrMalformedHash, err)
	}
	salt, saltErr := base64.RawStdEncoding.DecodeString(parts[4])
	key, keyErr := base64.RawStdEncoding.DecodeString(parts[5])
	if saltErr != nil || keyErr != nil {
		return Params{}, nil, nil, ErrMalformedHash
	}
	keyLength := len(key)
	if keyLength < 1 || keyLength > maxKeyBytes {
		return Params{}, nil, nil, ErrMalformedHash
	}
	params.KeyBytes = uint32(keyLength)
	return params, salt, key, nil
}
