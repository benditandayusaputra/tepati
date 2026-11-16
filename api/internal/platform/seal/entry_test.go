package seal

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

const testSeed = "c2VlZC11amktc2VnZWwtdGVwYXRpLTMyLWJ5dGUhISE="

func testKeyring(t *testing.T) Keyring {
	t.Helper()
	keyring, err := NewKeyring(testSeed)
	if err != nil {
		t.Fatal(err)
	}
	return keyring
}

func buildChain(t *testing.T, keyring Keyring, length int) []Entry {
	t.Helper()
	chainID := uuid.MustParse("0193f0a0-0000-7000-8000-000000000001")
	previous := genesisHash
	entries := make([]Entry, 0, length)
	for index := range length {
		entry := keyring.Sign(Entry{
			ID: uuid.New(), ChainType: "PARTNERSHIP", ChainID: chainID, Seq: int64(index + 1),
			EventType: "CLOSURE_ANNOUNCED", EntityType: "store_closure", EntityID: uuid.New(),
			EntityNumber: "PT-202612-000" + string(rune('1'+index)), ContentHash: make([]byte, 32),
			OccurredAt: time.Date(2026, 12, 9, 5, 30, 0, 123456789, time.UTC), PrevHash: previous,
		})
		previous = entry.EntryHash
		entries = append(entries, entry)
	}
	return entries
}

func TestFR_SIG_04_IntactChainVerifies(t *testing.T) {
	keyring := testKeyring(t)
	if err := VerifyChain(buildChain(t, keyring, 4), keyring.PublicKeys()); err != nil {
		t.Fatal(err)
	}
}

func TestFR_SIG_04_BrokenChainDetected(t *testing.T) {
	keyring := testKeyring(t)
	other, err := NewKeyring(base64.StdEncoding.EncodeToString([]byte("kunci-lain-bukan-kunci-tepati-32")))
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func([]Entry) []Entry{
		"satu karakter nomor berubah": func(e []Entry) []Entry { e[1].EntityNumber = strings.Replace(e[1].EntityNumber, "2", "3", 1); return e },
		"entri tengah dihapus":        func(e []Entry) []Entry { return append(e[:1], e[2:]...) },
		"urutan ditukar":              func(e []Entry) []Entry { e[1], e[2] = e[2], e[1]; return e },
		"tanda tangan dipalsukan":     func(e []Entry) []Entry { e[2].Signature[0] ^= 1; return e },
		"ditandatangani kunci lain":   func(e []Entry) []Entry { e[3] = other.Sign(e[3]); return e },
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			err := VerifyChain(corrupt(buildChain(t, keyring, 4)), keyring.PublicKeys())
			if !errors.Is(err, ErrChainBroken) {
				t.Fatalf("want ErrChainBroken, got %v", err)
			}
		})
	}
}

func TestBR_SIG_02_SignTruncatesToStoredPrecisionAndCodes(t *testing.T) {
	entry := testKeyring(t).Sign(Entry{OccurredAt: time.Date(2026, 12, 9, 5, 30, 0, 123456789, time.UTC), PrevHash: genesisHash})
	if entry.OccurredAt.Nanosecond() != 123456000 {
		t.Fatalf("want microsecond precision, got %d", entry.OccurredAt.Nanosecond())
	}
	if len(entry.Code) != 9 || entry.Code[4] != '-' {
		t.Fatalf("want XXXX-XXXX code, got %q", entry.Code)
	}
	if !ed25519.Verify(testKeyring(t).PublicKey(), entry.EntryHash, entry.Signature) {
		t.Fatal("want valid signature")
	}
}

func TestNewKeyringRejectsInvalidSeed(t *testing.T) {
	if _, err := NewKeyring("bukan-base64!"); !errors.Is(err, ErrInvalidSeed) {
		t.Fatalf("want ErrInvalidSeed, got %v", err)
	}
}
