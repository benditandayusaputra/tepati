package assembly

import (
	"context"

	"github.com/google/uuid"

	jastipstore "github.com/benditandayusaputra/tepati/api/internal/jastip/adapter/store"
	jastipusecase "github.com/benditandayusaputra/tepati/api/internal/jastip/usecase"
	ledgerstore "github.com/benditandayusaputra/tepati/api/internal/ledger/adapter/store"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

func (ops *Operations) wireLedger(deps OperationsDeps) {
	ops.Ledger = &ledgerusecase.Service{Store: ledgerstore.New(deps.Pool, deps.IDs), Clock: deps.Clock, IDs: deps.IDs}
	journal := ledgerJournal{ledger: ops.Ledger}
	ops.Drops.Journal = journal
	ops.Counts.Journal = journal
	ops.Settlements.Journal = journal
	ops.Deliveries.Journal = journal
	ops.Jastip = &jastipusecase.Service{Store: jastipstore.New(deps.Pool, deps.IDs), Journal: journal, Clock: deps.Clock, IDs: deps.IDs}
}

func (j ledgerJournal) JastipPaymentConfirmed(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipPayment, id)
}

func (j ledgerJournal) JastipLineBought(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipLine, id)
}

func (j ledgerJournal) JastipShippingPaid(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipShipping, id)
}

func (j ledgerJournal) JastipReceived(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipReceived, id)
}

func (j ledgerJournal) JastipDefaulted(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipDefaulted, id)
}

func (j ledgerJournal) JastipLateCancelled(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventJastipLateCancelled, id)
}

type ledgerJournal struct{ ledger *ledgerusecase.Service }

func (j ledgerJournal) record(ctx context.Context, event string, id uuid.UUID) error {
	return j.ledger.Record(ctx, event, id)
}

func (j ledgerJournal) DropDeparted(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventDropDeparted, id)
}

func (j ledgerJournal) DropStocked(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventDropStocked, id)
}

func (j ledgerJournal) DropCancelled(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventDropCancelled, id)
}

func (j ledgerJournal) DropConfirmed(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventDropConfirmed, id)
}

func (j ledgerJournal) CountRecorded(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventCountRecorded, id)
}

func (j ledgerJournal) CountConfirmed(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventCountConfirmed, id)
}

func (j ledgerJournal) CountCorrected(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventCountCorrected, id)
}

func (j ledgerJournal) PaymentConfirmed(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventPaymentConfirmed, id)
}

func (j ledgerJournal) FailedCharged(ctx context.Context, id uuid.UUID) error {
	return j.record(ctx, ledgerusecase.EventFailedCharged, id)
}
