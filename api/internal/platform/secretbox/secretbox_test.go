package secretbox

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"
)

type randomNonces struct{}

func (randomNonces) Bytes(n int) []byte {
	buffer := make([]byte, n)
	_, _ = rand.Read(buffer)
	return buffer
}

func testKey() string {
	return base64.StdEncoding.EncodeToString([]byte("kunci-uji-rekening-tepati-32byte"))
}

func TestNFR_11_AccountNumberRoundTrip(t *testing.T) {
	box, err := New(testKey(), randomNonces{})
	if err != nil {
		t.Fatal(err)
	}
	sealed := box.Seal("1234567890")
	if string(sealed) == "1234567890" {
		t.Fatal("want ciphertext")
	}
	plain, err := box.Open(sealed)
	if err != nil || plain != "1234567890" {
		t.Fatalf("want round trip, got %q %v", plain, err)
	}
}

func TestOpenRejectsTamperedCiphertext(t *testing.T) {
	box, err := New(testKey(), randomNonces{})
	if err != nil {
		t.Fatal(err)
	}
	sealed := box.Seal("1234567890")
	sealed[len(sealed)-1] ^= 1
	if _, err := box.Open(sealed); !errors.Is(err, ErrCannotDecrypt) {
		t.Fatalf("want ErrCannotDecrypt, got %v", err)
	}
	if _, err := New("pendek", randomNonces{}); !errors.Is(err, ErrInvalidKey) {
		t.Fatalf("want ErrInvalidKey, got %v", err)
	}
}
