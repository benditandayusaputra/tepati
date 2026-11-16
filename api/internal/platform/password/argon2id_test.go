package password

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

type fixedSalt struct{ value byte }

func (f fixedSalt) Bytes(n int) []byte { return bytes.Repeat([]byte{f.value}, n) }

type goldenVector struct {
	Pepper   string `json:"pepper"`
	Password string `json:"password"`
	SaltByte byte   `json:"saltByte"`
	Encoded  string `json:"encoded"`
}

func readGolden(t *testing.T) goldenVector {
	t.Helper()
	content, err := os.ReadFile("../../../testdata/golden/password-argon2id.json")
	if err != nil {
		t.Fatal(err)
	}
	var vector goldenVector
	if err := json.Unmarshal(content, &vector); err != nil {
		t.Fatal(err)
	}
	return vector
}

func TestBR_AUTH_02_HashMatchesGoldenVector(t *testing.T) {
	vector := readGolden(t)
	hasher := NewHasher([]byte(vector.Pepper), fixedSalt{vector.SaltByte})
	if got := hasher.Hash(vector.Password); got != vector.Encoded {
		t.Fatalf("want %s, got %s", vector.Encoded, got)
	}
}

func TestBR_AUTH_02_VerifyNeedsPepper(t *testing.T) {
	vector := readGolden(t)
	cases := []struct {
		name     string
		pepper   string
		password string
		isMatch  bool
	}{
		{"kata sandi dan pepper benar", vector.Pepper, vector.Password, true},
		{"kata sandi salah", vector.Pepper, vector.Password + "x", false},
		{"pepper berbeda", vector.Pepper + "x", vector.Password, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isMatch, _, err := NewHasher([]byte(tc.pepper), fixedSalt{1}).Verify(tc.password, vector.Encoded)
			if err != nil {
				t.Fatal(err)
			}
			if isMatch != tc.isMatch {
				t.Fatalf("want match %v", tc.isMatch)
			}
		})
	}
}

func TestBR_AUTH_02_OldParamsNeedRehash(t *testing.T) {
	vector := readGolden(t)
	weaker := Hasher{pepper: []byte(vector.Pepper), salts: fixedSalt{2}, params: Params{8192, 1, 1, 32}}
	encoded := weaker.Hash(vector.Password)
	isMatch, needsRehash, err := NewHasher([]byte(vector.Pepper), fixedSalt{2}).Verify(vector.Password, encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !isMatch || !needsRehash {
		t.Fatalf("want match needing rehash, got %v %v", isMatch, needsRehash)
	}
}

func TestVerifyRejectsMalformedHash(t *testing.T) {
	if _, _, err := NewHasher([]byte("p"), fixedSalt{1}).Verify("x", "$bcrypt$abc"); err == nil {
		t.Fatal("want error")
	}
}
