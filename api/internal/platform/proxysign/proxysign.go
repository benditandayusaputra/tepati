package proxysign

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	HeaderTimestamp = "X-Proxy-Timestamp"
	HeaderNonce     = "X-Proxy-Nonce"
	HeaderClientIP  = "X-Proxy-Client-IP"
	HeaderSignature = "X-Proxy-Signature"
)

const maxClockSkew = 60 * time.Second

var (
	ErrSignatureMismatch = errors.New("proxy signature mismatch")
	ErrClockSkew         = errors.New("proxy timestamp outside allowed skew")
	ErrNonceReused       = errors.New("proxy nonce reused")
)

type Request struct {
	Method        string
	PathWithQuery string
	Timestamp     string
	Nonce         string
	ClientIP      string
	Body          []byte
}

func Sign(secret []byte, request Request) string {
	bodyHash := sha256.Sum256(request.Body)
	canonical := strings.Join([]string{
		strings.ToUpper(request.Method),
		request.PathWithQuery,
		request.Timestamp,
		request.Nonce,
		request.ClientIP,
		hex.EncodeToString(bodyHash[:]),
	}, "\n")
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

type Clock interface {
	Now() time.Time
}

type Verifier struct {
	secret []byte
	clock  Clock
	mu     sync.Mutex
	nonces map[string]time.Time
}

func NewVerifier(secret []byte, clock Clock) *Verifier {
	return &Verifier{secret: secret, clock: clock, nonces: map[string]time.Time{}}
}

func (v *Verifier) Verify(request Request, signature string) error {
	expected := Sign(v.secret, request)
	if !hmac.Equal([]byte(expected), []byte(strings.ToLower(signature))) {
		return ErrSignatureMismatch
	}
	if !v.isWithinSkew(request.Timestamp) {
		return ErrClockSkew
	}
	return v.rememberNonce(request.Nonce)
}

func (v *Verifier) isWithinSkew(timestamp string) bool {
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	skew := v.clock.Now().Sub(time.Unix(seconds, 0))
	return skew.Abs() <= maxClockSkew
}

func (v *Verifier) rememberNonce(nonce string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.clock.Now()
	for seen, at := range v.nonces {
		if now.Sub(at) > 2*maxClockSkew {
			delete(v.nonces, seen)
		}
	}
	if _, seen := v.nonces[nonce]; seen || nonce == "" {
		return ErrNonceReused
	}
	v.nonces[nonce] = now
	return nil
}
