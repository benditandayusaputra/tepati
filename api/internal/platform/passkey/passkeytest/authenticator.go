package passkeytest

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"testing"

	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
)

const (
	flagUserPresent    byte = 0x01
	FlagUserVerified   byte = 0x04
	flagBackupEligible byte = 0x08
	flagBackupState    byte = 0x10
	flagAttestedData   byte = 0x40
)

type Authenticator struct {
	t            testing.TB
	key          *ecdsa.PrivateKey
	credentialID []byte
	userHandle   []byte
	RPID         string
	Origin       string
	Counter      uint32
	Flags        byte
}

func New(t testing.TB, rpID, origin string) *Authenticator {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	credentialID := make([]byte, 16)
	_, _ = rand.Read(credentialID)
	return &Authenticator{
		t: t, key: key, credentialID: credentialID, RPID: rpID, Origin: origin,
		Flags: flagUserPresent | FlagUserVerified | flagBackupEligible | flagBackupState,
	}
}

func encode(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }

func (v *Authenticator) clientData(kind, challenge string) []byte {
	data, err := json.Marshal(map[string]any{"type": kind, "challenge": challenge, "origin": v.Origin, "crossOrigin": false})
	if err != nil {
		v.t.Fatal(err)
	}
	return data
}

func (v *Authenticator) authenticatorData(extraFlags byte, attested []byte) []byte {
	rpHash := sha256.Sum256([]byte(v.RPID))
	data := append([]byte{}, rpHash[:]...)
	data = append(data, v.Flags|extraFlags)
	data = binary.BigEndian.AppendUint32(data, v.Counter)
	return append(data, attested...)
}

func (v *Authenticator) coseKey() []byte {
	key := webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256)},
		Curve:         1,
		XCoord:        v.key.X.FillBytes(make([]byte, 32)),
		YCoord:        v.key.Y.FillBytes(make([]byte, 32)),
	}
	encoded, err := webauthncbor.Marshal(key)
	if err != nil {
		v.t.Fatal(err)
	}
	return encoded
}

func (v *Authenticator) Create(challenge string, userHandle []byte) []byte {
	v.userHandle = userHandle
	attested := make([]byte, 16)
	attested = binary.BigEndian.AppendUint16(attested, uint16(len(v.credentialID)))
	attested = append(attested, v.credentialID...)
	attested = append(attested, v.coseKey()...)
	attestation, err := webauthncbor.Marshal(map[string]any{
		"fmt": "none", "attStmt": map[string]any{}, "authData": v.authenticatorData(flagAttestedData, attested),
	})
	if err != nil {
		v.t.Fatal(err)
	}
	return v.marshalResponse(map[string]any{
		"clientDataJSON":    encode(v.clientData("webauthn.create", challenge)),
		"attestationObject": encode(attestation),
		"transports":        []string{"internal"},
	})
}

func (v *Authenticator) Get(challenge string) []byte {
	clientData := v.clientData("webauthn.get", challenge)
	authData := v.authenticatorData(0, nil)
	clientHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(append([]byte{}, authData...), clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, v.key, digest[:])
	if err != nil {
		v.t.Fatal(err)
	}
	return v.marshalResponse(map[string]any{
		"clientDataJSON":    encode(clientData),
		"authenticatorData": encode(authData),
		"signature":         encode(signature),
		"userHandle":        encode(v.userHandle),
	})
}

func (v *Authenticator) marshalResponse(response map[string]any) []byte {
	body, err := json.Marshal(map[string]any{
		"id": encode(v.credentialID), "rawId": encode(v.credentialID), "type": "public-key",
		"response": response, "clientExtensionResults": map[string]any{},
	})
	if err != nil {
		v.t.Fatal(err)
	}
	return body
}
