package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	auditReopenAction = "LEDGER_PERIOD_REOPENED"
	auditPeriodEntity = "LEDGER_PERIOD"
	monthKeyLayout    = "2006-01"
	blockerSeparator  = ", "
)

var (
	ErrPeriodNotReopenable = kernel.Rule("PERIOD_NOT_REOPENABLE")
	ErrPeriodClosed        = kernel.Rule("PERIOD_ALREADY_CLOSED")
	blockerText            = map[string]string{
		domain.CheckMonthEnded:    "bulan belum berakhir",
		domain.CheckDepreciation:  "penyusutan belum diposting",
		domain.CheckTrialBalanced: "neraca saldo tidak seimbang",
	}
)

type PeriodRepository interface {
	Periods(ctx context.Context, orgID uuid.UUID) ([]PeriodRecord, error)
	ClosePeriod(ctx context.Context, orgID uuid.UUID, close PeriodClose) (bool, error)
	ReopenPeriod(ctx context.Context, orgID uuid.UUID, reopen PeriodReopen) (bool, error)
	RecordAudit(ctx context.Context, entry AuditRecord) error
	OperationalWarnings(ctx context.Context, orgID uuid.UUID) (OperationalCounts, error)
}

type PeriodRecord struct {
	Month, ClosedAt time.Time
	ReopenedAt      *time.Time
	ReopenReason    string
}

type PeriodClose struct {
	Month, At time.Time
	By        uuid.UUID
}

type PeriodReopen struct {
	Month, At time.Time
	By        uuid.UUID
	Reason    string
}

type AuditRecord struct {
	ID, ActorID, OrgID, EntityID uuid.UUID
	Action, EntityType, IP       string
	Metadata                     map[string]string
	At                           time.Time
}

type OperationalCounts struct {
	GoodsInTransit, OpenDisputes int64
}

type PeriodsView struct {
	Month      time.Time
	Checklist  []domain.ClosingCheck
	CanClose   bool
	IsClosed   bool
	Periods    []PeriodRecord
	LastClosed *time.Time
}

type ReopenInput struct {
	Month  time.Time
	Reason string
}

func (s *Service) Periods(ctx context.Context, actor Actor, month time.Time) (PeriodsView, error) {
	view := PeriodsView{Checklist: []domain.ClosingCheck{}, Periods: []PeriodRecord{}}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return view, err
	}
	view.Month = firstOfMonth(month)
	if month.IsZero() {
		view.Month = firstOfMonth(localDate(s.Clock.Now(), book.Zone)).AddDate(0, -1, 0)
	}
	if view.Periods, err = repo.Periods(ctx, book.OrgID); err != nil {
		return view, err
	}
	view.LastClosed, view.IsClosed = closedState(view.Periods, view.Month)
	view.Checklist, err = s.checklist(ctx, repo, book, view.Month)
	view.CanClose = domain.CanClose(view.Checklist)
	return view, err
}

func closedState(periods []PeriodRecord, month time.Time) (*time.Time, bool) {
	var last *time.Time
	isClosed := false
	for index := range periods {
		if periods[index].ReopenedAt != nil {
			continue
		}
		if last == nil || periods[index].Month.After(*last) {
			last = &periods[index].Month
		}
		isClosed = isClosed || periods[index].Month.Equal(month)
	}
	return last, isClosed
}

func (s *Service) ClosePeriod(ctx context.Context, actor Actor, month time.Time) error {
	month = firstOfMonth(month)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, actor)
		if err != nil {
			return err
		}
		checks, err := s.checklist(ctx, repo, book, month)
		if err != nil {
			return err
		}
		if !domain.CanClose(checks) {
			return ErrClosingBlocked.With("daftar", blockersOf(checks))
		}
		isClosed, err := repo.ClosePeriod(ctx, book.OrgID, PeriodClose{Month: month, At: s.Clock.Now(), By: actor.UserID})
		if err == nil && !isClosed {
			return ErrPeriodClosed
		}
		return err
	})
}

func blockersOf(checks []domain.ClosingCheck) string {
	blockers := []string{}
	for _, check := range checks {
		if !check.IsBlocking || check.IsPassed {
			continue
		}
		if check.Code == domain.CheckNoNegativeStock {
			for _, name := range check.Names {
				blockers = append(blockers, "stok "+name+" minus")
			}
			continue
		}
		blockers = append(blockers, blockerText[check.Code])
	}
	return strings.Join(blockers, blockerSeparator)
}

func (s *Service) checklist(ctx context.Context, repo Repository, book Book, month time.Time) ([]domain.ClosingCheck, error) {
	facts := domain.ClosingFacts{HasMonthEnded: month.Before(firstOfMonth(localDate(s.Clock.Now(), book.Zone)))}
	due, err := s.dueIn(ctx, repo, book, month)
	if err != nil {
		return nil, err
	}
	facts.IsDepreciationDone = len(due) == 0
	totals, err := repo.AccountTotals(ctx, book.OrgID, Period{From: beginningOfTime, To: monthEnd(month)})
	if err != nil {
		return nil, err
	}
	trial := domain.TrialBalanceOf(totals)
	facts.IsTrialBalanced = trial.TotalDebit == trial.TotalCredit
	if facts.NegativeProducts, err = repo.NegativeProducts(ctx, book.OrgID); err != nil {
		return nil, err
	}
	counts, err := repo.OperationalWarnings(ctx, book.OrgID)
	facts.GoodsInTransit, facts.OpenDisputes = counts.GoodsInTransit, counts.OpenDisputes
	return domain.ChecklistOf(facts), err
}

func (s *Service) ReopenPeriod(ctx context.Context, signer Signer, input ReopenInput) error {
	if !signer.HasFreshStepUp {
		return ErrStepUpRequired
	}
	reason, err := domain.ReopenReason(input.Reason)
	if err != nil {
		return err
	}
	month := firstOfMonth(input.Month)
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, err := s.ownBook(ctx, repo, Actor{UserID: signer.UserID})
		if err != nil {
			return err
		}
		reopen := PeriodReopen{Month: month, At: s.Clock.Now(), By: signer.UserID, Reason: reason}
		isReopened, err := repo.ReopenPeriod(ctx, book.OrgID, reopen)
		if err != nil || !isReopened {
			return firstError(err, ErrPeriodNotReopenable)
		}
		key := month.Format(monthKeyLayout)
		return repo.RecordAudit(ctx, AuditRecord{
			ID: s.IDs.NewID(), ActorID: signer.UserID, OrgID: book.OrgID, EntityID: uuid.NewSHA1(book.OrgID, []byte(key)),
			Action: auditReopenAction, EntityType: auditPeriodEntity, IP: signer.IP,
			Metadata: map[string]string{"month": key, "reason": reason}, At: reopen.At,
		})
	})
}
