package canonical

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

type goldenCase struct {
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	Canonical string          `json:"canonical"`
	SHA256    string          `json:"sha256"`
}

func readGolden(t *testing.T) []goldenCase {
	t.Helper()
	content, err := os.ReadFile("../../../testdata/golden/canonical.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []goldenCase `json:"cases"`
	}
	if err := json.Unmarshal(content, &golden); err != nil {
		t.Fatal(err)
	}
	return golden.Cases
}

func decodeValue(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatal(err)
	}
	return integersOf(t, value)
}

func integersOf(t *testing.T, value any) any {
	switch typed := value.(type) {
	case map[string]any:
		for key, item := range typed {
			typed[key] = integersOf(t, item)
		}
	case []any:
		for index, item := range typed {
			typed[index] = integersOf(t, item)
		}
	case json.Number:
		number, err := typed.Int64()
		if err != nil {
			t.Fatal(err)
		}
		return number
	}
	return value
}

func TestBR_DOC_01_CanonicalMatchesGoldenVectors(t *testing.T) {
	for _, tc := range readGolden(t) {
		t.Run(tc.Name, func(t *testing.T) {
			encoded, sum, err := Hash(decodeValue(t, tc.Input))
			if err != nil {
				t.Fatal(err)
			}
			if string(encoded) != tc.Canonical || hex.EncodeToString(sum) != tc.SHA256 {
				t.Fatalf("got %s %x", encoded, sum)
			}
		})
	}
}

func TestBR_DOC_01_RejectsFloatsBooleansAndNull(t *testing.T) {
	for _, value := range []any{1.5, true, nil, map[string]any{"a": 2.0}} {
		if _, err := Marshal(value); !errors.Is(err, ErrUnsupportedValue) {
			t.Errorf("%v: want ErrUnsupportedValue, got %v", value, err)
		}
	}
}
