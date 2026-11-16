package proxysign

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"
)

type goldenFile struct {
	Secret string       `json:"secret"`
	Cases  []goldenCase `json:"cases"`
}

type goldenCase struct {
	Name          string `json:"name"`
	Method        string `json:"method"`
	PathWithQuery string `json:"pathWithQuery"`
	Timestamp     string `json:"timestamp"`
	Nonce         string `json:"nonce"`
	ClientIP      string `json:"clientIp"`
	Body          string `json:"body"`
	Signature     string `json:"signature"`
}

func (g goldenCase) request() Request {
	return Request{g.Method, g.PathWithQuery, g.Timestamp, g.Nonce, g.ClientIP, []byte(g.Body)}
}

func readGolden(t *testing.T) goldenFile {
	t.Helper()
	content, err := os.ReadFile("../../../testdata/golden/proxy-signature.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden goldenFile
	if err := json.Unmarshal(content, &golden); err != nil {
		t.Fatal(err)
	}
	return golden
}

func TestSignMatchesGoldenVectors(t *testing.T) {
	golden := readGolden(t)
	for _, tc := range golden.Cases {
		t.Run(tc.Name, func(t *testing.T) {
			if got := Sign([]byte(golden.Secret), tc.request()); got != tc.Signature {
				t.Fatalf("want %s, got %s", tc.Signature, got)
			}
		})
	}
}

type fixedClock struct{ now time.Time }

func (f fixedClock) Now() time.Time { return f.now }

func verifierAt(t *testing.T, offset time.Duration) (*Verifier, goldenCase, string) {
	t.Helper()
	golden := readGolden(t)
	tc := golden.Cases[0]
	seconds, err := strconv.ParseInt(tc.Timestamp, 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	clock := fixedClock{time.Unix(seconds, 0).Add(offset)}
	return NewVerifier([]byte(golden.Secret), clock), tc, golden.Secret
}

func TestVerifyAcceptsSignatureWithinSkew(t *testing.T) {
	verifier, tc, _ := verifierAt(t, 60*time.Second)
	if err := verifier.Verify(tc.request(), tc.Signature); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyRejectsClockSkewOf61Seconds(t *testing.T) {
	verifier, tc, _ := verifierAt(t, 61*time.Second)
	if err := verifier.Verify(tc.request(), tc.Signature); !errors.Is(err, ErrClockSkew) {
		t.Fatalf("want ErrClockSkew, got %v", err)
	}
}

func TestVerifyRejectsReusedNonce(t *testing.T) {
	verifier, tc, _ := verifierAt(t, 0)
	if err := verifier.Verify(tc.request(), tc.Signature); err != nil {
		t.Fatal(err)
	}
	if err := verifier.Verify(tc.request(), tc.Signature); !errors.Is(err, ErrNonceReused) {
		t.Fatalf("want ErrNonceReused, got %v", err)
	}
}

func TestVerifyRejectsTamperedBody(t *testing.T) {
	verifier, tc, _ := verifierAt(t, 0)
	request := tc.request()
	request.Body = append(request.Body, ' ')
	if err := verifier.Verify(request, tc.Signature); !errors.Is(err, ErrSignatureMismatch) {
		t.Fatalf("want ErrSignatureMismatch, got %v", err)
	}
}
