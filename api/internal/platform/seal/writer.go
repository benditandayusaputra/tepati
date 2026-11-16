package seal

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/database"
	"github.com/benditandayusaputra/tepati/api/internal/platform/seal/sealdb"
)

const (
	keyIDBytes      = 8
	storedPrecision = time.Microsecond
)

var ErrInvalidSeed = errors.New("seal private key must be a base64 ed25519 seed of 32 bytes")

type Keyring struct {
	private ed25519.PrivateKey
	keyID   string
}

func NewKeyring(encodedSeed string) (Keyring, error) {
	seed, err := base64.StdEncoding.DecodeString(encodedSeed)
	if err != nil || len(seed) != ed25519.SeedSize {
		return Keyring{}, ErrInvalidSeed
	}
	private := ed25519.NewKeyFromSeed(seed)
	return Keyring{private: private, keyID: KeyIDOf(private.Public().(ed25519.PublicKey))}, nil
}

func KeyIDOf(public ed25519.PublicKey) string {
	sum := sha256.Sum256(public)
	return hex.EncodeToString(sum[:keyIDBytes])
}

func (k Keyring) PublicKey() ed25519.PublicKey {
	return k.private.Public().(ed25519.PublicKey)
}

func (k Keyring) KeyID() string {
	return k.keyID
}

func (k Keyring) PublicKeys() map[string]ed25519.PublicKey {
	return map[string]ed25519.PublicKey{k.keyID: k.PublicKey()}
}

func (k Keyring) Sign(entry Entry) Entry {
	entry.OccurredAt = entry.OccurredAt.UTC().Truncate(storedPrecision)
	entry.EntryHash = ComputeEntryHash(entry)
	entry.Signature = ed25519.Sign(k.private, entry.EntryHash)
	entry.KeyID = k.keyID
	entry.Code = CodeOf(entry.EntryHash)
	return entry
}

type IDGenerator interface {
	NewID() uuid.UUID
}

type Writer struct {
	keyring Keyring
	ids     IDGenerator
}

func NewWriter(keyring Keyring, ids IDGenerator) Writer {
	return Writer{keyring: keyring, ids: ids}
}

type Input struct {
	ChainType    string
	ChainID      uuid.UUID
	EventType    string
	EntityType   string
	EntityID     uuid.UUID
	EntityNumber string
	ContentHash  []byte
	ActorUserID  *uuid.UUID
	ActorOrgID   *uuid.UUID
	OccurredAt   time.Time
}

type Ref struct {
	ID   uuid.UUID
	Code string
}

func (w Writer) Append(ctx context.Context, db sealdb.DBTX, input Input) (Ref, error) {
	queries := sealdb.New(db)
	if err := queries.LockSealChain(ctx, input.ChainType+":"+input.ChainID.String()); err != nil {
		return Ref{}, fmt.Errorf("lock seal chain: %w", err)
	}
	seq, previous, err := chainHead(ctx, queries, input)
	if err != nil {
		return Ref{}, err
	}
	entry := w.keyring.Sign(Entry{
		ID: w.ids.NewID(), ChainType: input.ChainType, ChainID: input.ChainID, Seq: seq,
		EventType: input.EventType, EntityType: input.EntityType, EntityID: input.EntityID,
		EntityNumber: input.EntityNumber, ContentHash: input.ContentHash, ActorUserID: input.ActorUserID,
		ActorOrgID: input.ActorOrgID, OccurredAt: input.OccurredAt, PrevHash: previous,
	})
	if err := queries.InsertSeal(ctx, insertParams(entry)); err != nil {
		return Ref{}, fmt.Errorf("insert seal: %w", err)
	}
	return Ref{ID: entry.ID, Code: entry.Code}, nil
}

func chainHead(ctx context.Context, queries *sealdb.Queries, input Input) (int64, []byte, error) {
	last, err := queries.LastSealOfChain(ctx, sealdb.LastSealOfChainParams{ChainType: input.ChainType, ChainID: input.ChainID})
	if database.IsNoRows(err) {
		return 1, genesisHash, nil
	}
	if err != nil {
		return 0, nil, fmt.Errorf("read seal chain head: %w", err)
	}
	return last.Seq + 1, last.EntryHash, nil
}

func insertParams(entry Entry) sealdb.InsertSealParams {
	return sealdb.InsertSealParams{
		ID: entry.ID, ChainType: entry.ChainType, ChainID: entry.ChainID, Seq: entry.Seq,
		EventType: entry.EventType, EntityType: entry.EntityType, EntityID: entry.EntityID,
		EntityNumber: entry.EntityNumber, ContentHash: entry.ContentHash, ActorUserID: entry.ActorUserID,
		ActorOrgID: entry.ActorOrgID, OccurredAt: entry.OccurredAt, PrevHash: entry.PrevHash,
		EntryHash: entry.EntryHash, Signature: entry.Signature, KeyID: entry.KeyID, Code: entry.Code,
	}
}

func EntryFromRow(row sealdb.Seal) Entry {
	return Entry{
		ID: row.ID, ChainType: row.ChainType, ChainID: row.ChainID, Seq: row.Seq, EventType: row.EventType,
		EntityType: row.EntityType, EntityID: row.EntityID, EntityNumber: row.EntityNumber,
		ContentHash: row.ContentHash, ActorUserID: row.ActorUserID, ActorOrgID: row.ActorOrgID,
		OccurredAt: row.OccurredAt, PrevHash: row.PrevHash, EntryHash: row.EntryHash,
		Signature: row.Signature, KeyID: row.KeyID, Code: row.Code,
	}
}
