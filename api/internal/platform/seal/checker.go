package seal

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/platform/seal/sealdb"
)

const securityEventInvalid = "seal_invalid"

type Checker struct {
	db     sealdb.DBTX
	keys   map[string]ed25519.PublicKey
	logger *slog.Logger
}

func NewChecker(db sealdb.DBTX, keys map[string]ed25519.PublicKey, logger *slog.Logger) Checker {
	return Checker{db: db, keys: keys, logger: logger}
}

func (c Checker) VerifyAllChains(ctx context.Context) (int, error) {
	queries := sealdb.New(c.db)
	chains, err := queries.ListSealChains(ctx)
	if err != nil {
		return 0, fmt.Errorf("list seal chains: %w", err)
	}
	broken := 0
	for _, chain := range chains {
		if err := c.verifyChain(ctx, queries, chain); err != nil {
			broken++
		}
	}
	return broken, nil
}

func (c Checker) verifyChain(ctx context.Context, queries *sealdb.Queries, chain sealdb.ListSealChainsRow) error {
	rows, err := queries.ListSealChain(ctx, sealdb.ListSealChainParams(chain))
	if err != nil {
		return fmt.Errorf("list seal chain: %w", err)
	}
	entries := make([]Entry, 0, len(rows))
	for _, row := range rows {
		entries = append(entries, EntryFromRow(row))
	}
	if err := VerifyChain(entries, c.keys); err != nil {
		c.report(chain.ChainType, chain.ChainID, err)
		return err
	}
	return nil
}

func (c Checker) VerifyEntity(ctx context.Context, entityType string, entityID uuid.UUID) error {
	rows, err := sealdb.New(c.db).ListSealsForEntity(ctx, sealdb.ListSealsForEntityParams{EntityType: entityType, EntityID: entityID})
	if err != nil {
		return fmt.Errorf("list seals for entity: %w", err)
	}
	for _, row := range rows {
		if err := VerifyEntry(EntryFromRow(row), c.keys); err != nil {
			c.report(row.ChainType, row.ChainID, err)
			return err
		}
	}
	return nil
}

func (c Checker) report(chainType string, chainID uuid.UUID, cause error) {
	c.logger.Warn(securityEventInvalid,
		slog.String("event", securityEventInvalid),
		slog.String("chain_type", chainType),
		slog.String("chain_id", chainID.String()),
		slog.String("reason", cause.Error()),
	)
}
