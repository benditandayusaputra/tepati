package usecase

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	QuickMoneyIn  = "MONEY_IN"
	QuickMoneyOut = "MONEY_OUT"
	QuickTransfer = "TRANSFER"
	QuickCapital  = "CAPITAL"
	QuickDrawing  = "DRAWING"
	QuickPayDebt  = "PAY_DEBT"
)

var (
	ErrAlreadyReversed = kernel.Rule("JOURNAL_ALREADY_REVERSED")
	ErrQuickInvalid    = kernel.Invalid("type", "TRANSACTION_INVALID")
)

type ManualInput struct {
	Date        time.Time
	Description string
	Lines       []domain.Line
}

func (s *Service) PostManual(ctx context.Context, actor Actor, input ManualInput) (uuid.UUID, error) {
	var entryID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		if err := ensureAccounts(book, input.Lines); err != nil {
			return err
		}
		entryID, err = s.post(ctx, repo, book, draft{
			orgID: book.OrgID, at: input.Date, kind: domain.KindManual, confirmation: domain.SelfRecorded,
			description: strings.TrimSpace(input.Description), createdBy: &actor.UserID, lines: input.Lines,
		})
		if err == nil && entryID == uuid.Nil {
			return domain.Validate(input.Lines)
		}
		return err
	})
	return entryID, err
}

func ensureAccounts(book Book, lines []domain.Line) error {
	allowed := domain.AccountsFor(book.Role)
	for _, line := range lines {
		if !slices.ContainsFunc(allowed, func(account domain.Account) bool { return account.Code == line.Account }) {
			return domain.ErrUnknownAccount
		}
	}
	return nil
}

type QuickInput struct {
	Type          string
	Amount        int64
	Date          time.Time
	Description   string
	Account       string
	CashAccount   string
	TargetAccount string
	PartnershipID *uuid.UUID
}

func (s *Service) PostQuick(ctx context.Context, actor Actor, input QuickInput) (uuid.UUID, error) {
	journal, err := quickJournal(input)
	if err != nil {
		return uuid.Nil, err
	}
	return s.PostManual(ctx, actor, ManualInput{Date: input.Date, Description: input.Description, Lines: journal.Lines()})
}

func quickJournal(input QuickInput) (*domain.Builder, error) {
	if input.Amount <= 0 || (input.CashAccount != domain.Cash && input.CashAccount != domain.Bank) {
		return nil, ErrQuickInvalid
	}
	tag := ""
	if input.PartnershipID != nil {
		tag = input.PartnershipID.String()
	}
	journal := domain.NewBuilder()
	switch input.Type {
	case QuickMoneyIn:
		return journal.Move(input.CashAccount, input.Account, input.Amount, tag), nil
	case QuickMoneyOut:
		return journal.Move(input.Account, input.CashAccount, input.Amount, tag), nil
	case QuickTransfer:
		return journal.Move(input.TargetAccount, input.CashAccount, input.Amount, ""), nil
	case QuickCapital:
		return journal.Move(input.CashAccount, domain.OwnerCapital, input.Amount, ""), nil
	case QuickDrawing:
		return journal.Move(domain.Drawings, input.CashAccount, input.Amount, ""), nil
	case QuickPayDebt:
		return journal.Move(domain.AccountsPayable, input.CashAccount, input.Amount, ""), nil
	}
	return nil, ErrQuickInvalid
}

func (s *Service) Reverse(ctx context.Context, actor Actor, entryID uuid.UUID) (uuid.UUID, error) {
	var reversalID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		entry, err := repo.Entry(ctx, book.OrgID, entryID)
		if err != nil {
			return err
		}
		if entry.IsReversed || entry.Kind == domain.KindReversal {
			return ErrAlreadyReversed
		}
		reversalID, err = s.post(ctx, repo, book, draft{
			orgID: book.OrgID, at: s.Clock.Now(), kind: domain.KindReversal, confirmation: domain.SelfRecorded,
			description: "Pembalik " + entry.Number, createdBy: &actor.UserID, reverses: &entry.ID, lines: domain.Reverse(entry.Lines),
		})
		return err
	})
	return reversalID, err
}

func (s *Service) PostOpening(ctx context.Context, actor Actor, amounts map[string]int64) (uuid.UUID, error) {
	var entryID uuid.UUID
	err := s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		journal := openingJournal(amounts)
		lines := journal.Lines()
		if err := ensureAccounts(book, lines); err != nil {
			return err
		}
		entryID, err = s.post(ctx, repo, book, draft{
			orgID: book.OrgID, at: book.StartedOn, kind: domain.KindOpening, confirmation: domain.SelfRecorded,
			description: "Saldo awal", createdBy: &actor.UserID, lines: lines,
		})
		return err
	})
	return entryID, err
}

func openingJournal(amounts map[string]int64) *domain.Builder {
	journal := domain.NewBuilder()
	for code, amount := range amounts {
		if amount <= 0 || code == domain.OwnerCapital {
			continue
		}
		if domain.IsDebitNormal(code) {
			journal.Debit(code, amount, "").Credit(domain.OwnerCapital, amount, "")
		} else {
			journal.Credit(code, amount, "").Debit(domain.OwnerCapital, amount, "")
		}
	}
	return journal
}
