package kernel_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/platform/canonical"
)

type inPersonGolden struct {
	Master  string          `json:"master"`
	Payload json.RawMessage `json:"payload"`
	HashHex string          `json:"hash_hex"`
	Cases   []struct {
		Name       string    `json:"name"`
		UserID     string    `json:"user_id"`
		Version    int       `json:"version"`
		RecordedAt time.Time `json:"recorded_at"`
		KeyHex     string    `json:"key_hex"`
		Step       int64     `json:"step"`
		Code       string    `json:"code"`
	} `json:"cases"`
}

func readInPersonGolden(t *testing.T) (inPersonGolden, []byte) {
	t.Helper()
	raw, err := os.ReadFile("../../testdata/golden/inperson.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden inPersonGolden
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(golden.Payload, &payload); err != nil {
		t.Fatal(err)
	}
	_, hash, err := canonical.Hash(normalized(payload))
	if err != nil {
		t.Fatal(err)
	}
	return golden, hash
}

func normalized(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		out := map[string]any{}
		for key, item := range typed {
			out[key] = normalized(item)
		}
		return out
	case []any:
		out := make([]any, 0, len(typed))
		for _, item := range typed {
			out = append(out, normalized(item))
		}
		return out
	case float64:
		return int64(typed)
	default:
		return value
	}
}

func TestBR_KLG_10_GoldenVectorsMatchTypeScript(t *testing.T) {
	golden, hash := readInPersonGolden(t)
	if hex.EncodeToString(hash) != golden.HashHex {
		t.Fatalf("payload hash = %x", hash)
	}
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			key := kernel.InPersonKey([]byte(golden.Master), tc.UserID, tc.Version)
			if hex.EncodeToString(key) != tc.KeyHex {
				t.Fatalf("key = %x", key)
			}
			if step := kernel.InPersonStepOf(tc.RecordedAt); step != tc.Step {
				t.Fatalf("step = %d", step)
			}
			if code := kernel.InPersonCode(key, hash, tc.Step); code != tc.Code {
				t.Fatalf("code = %s, want %s", code, tc.Code)
			}
		})
	}
}

func TestBR_KLG_02_03_CodeBoundToPayloadAndNeighborSteps(t *testing.T) {
	golden, hash := readInPersonGolden(t)
	first := golden.Cases[0]
	key := kernel.InPersonKey([]byte(golden.Master), first.UserID, first.Version)
	cases := []struct {
		name string
		at   time.Time
		hash []byte
		want bool
	}{
		{"langkah yang sama", first.RecordedAt, hash, true},
		{"satu langkah sesudahnya", first.RecordedAt.Add(kernel.InPersonStep), hash, true},
		{"dua langkah sesudahnya", first.RecordedAt.Add(2 * kernel.InPersonStep), hash, false},
		{"jumlah diubah satu", first.RecordedAt, append([]byte{1}, hash[1:]...), false},
	}
	for _, tc := range cases {
		if got := kernel.IsInPersonCodeValid(key, tc.hash, first.Code, tc.at); got != tc.want {
			t.Errorf("%s: valid = %v", tc.name, got)
		}
	}
}

func TestBR_PWA_07_DeviceTimeTooFarAheadUsesReceivedTime(t *testing.T) {
	received := time.Date(2026, 12, 2, 1, 0, 0, 0, time.UTC)
	if got := kernel.InPersonRecordedAt(received.Add(6*time.Minute), received); !got.Equal(received) {
		t.Fatalf("got %v", got)
	}
	device := received.Add(-time.Hour)
	if got := kernel.InPersonRecordedAt(device, received); !got.Equal(device) {
		t.Fatalf("got %v", got)
	}
}
