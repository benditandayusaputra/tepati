package seal

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base32"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	hashVersion   = "tepati-seal-v1"
	codeBytes     = 5
	codeGroupSize = 4
)

var (
	ErrChainBroken = errors.New("seal chain broken")
	genesisHash    = make([]byte, sha256.Size)
	codeEncoding   = base32.StdEncoding.WithPadding(base32.NoPadding)
)

type Entry struct {
	ID           uuid.UUID
	ChainType    string
	ChainID      uuid.UUID
	Seq          int64
	EventType    string
	EntityType   string
	EntityID     uuid.UUID
	EntityNumber string
	ContentHash  []byte
	ActorUserID  *uuid.UUID
	ActorOrgID   *uuid.UUID
	OccurredAt   time.Time
	PrevHash     []byte
	EntryHash    []byte
	Signature    []byte
	KeyID        string
	Code         string
}

func ComputeEntryHash(entry Entry) []byte {
	fields := []string{
		hashVersion,
		entry.ChainType,
		entry.ChainID.String(),
		strconv.FormatInt(entry.Seq, 10),
		entry.EventType,
		entry.EntityType,
		entry.EntityID.String(),
		entry.EntityNumber,
		hex.EncodeToString(entry.ContentHash),
		optionalID(entry.ActorUserID),
		optionalID(entry.ActorOrgID),
		entry.OccurredAt.UTC().Format(time.RFC3339Nano),
		hex.EncodeToString(entry.PrevHash),
	}
	sum := sha256.Sum256([]byte(strings.Join(fields, "\n")))
	return sum[:]
}

func optionalID(id *uuid.UUID) string {
	if id == nil {
		return ""
	}
	return id.String()
}

func CodeOf(entryHash []byte) string {
	raw := codeEncoding.EncodeToString(entryHash[:codeBytes])
	return raw[:codeGroupSize] + "-" + raw[codeGroupSize:]
}

type ChainBreak struct {
	Seq    int64
	Reason string
}

func (b ChainBreak) Error() string {
	return fmt.Sprintf("%s at seq %d: %s", ErrChainBroken, b.Seq, b.Reason)
}

func (b ChainBreak) Unwrap() error {
	return ErrChainBroken
}

func VerifyChain(entries []Entry, keys map[string]ed25519.PublicKey) error {
	previous := genesisHash
	for index, entry := range entries {
		if entry.Seq != int64(index+1) {
			return ChainBreak{entry.Seq, "nomor urut melompat"}
		}
		if string(entry.PrevHash) != string(previous) {
			return ChainBreak{entry.Seq, "hash entri sebelumnya tidak cocok"}
		}
		if err := VerifyEntry(entry, keys); err != nil {
			return err
		}
		previous = entry.EntryHash
	}
	return nil
}

func VerifyEntry(entry Entry, keys map[string]ed25519.PublicKey) error {
	if string(ComputeEntryHash(entry)) != string(entry.EntryHash) {
		return ChainBreak{entry.Seq, "isi entri berubah"}
	}
	key, found := keys[entry.KeyID]
	if !found || !ed25519.Verify(key, entry.EntryHash, entry.Signature) {
		return ChainBreak{entry.Seq, "tanda tangan tidak sah"}
	}
	return nil
}
