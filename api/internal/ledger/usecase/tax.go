package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	sourceTaxEstimate = "TAX_ESTIMATE"
	sourceTaxPayment  = "TAX_PAYMENT"
	taxSourcePrefix   = "tax:"
)

var (
	ErrTaxNotEligible = kernel.Rule("TAX_NOT_ELIGIBLE")
	ErrTaxMonthOpen   = kernel.Rule("TAX_MONTH_OPEN")
	ErrTaxNothingDue  = kernel.Rule("TAX_NOTHING_DUE")
	ErrTaxAlreadyPaid = kernel.Rule("TAX_ALREADY_PAID")
)

type TaxRepository interface {
	TaxRecords(ctx context.Context, orgID uuid.UUID, from, to time.Time) ([]domain.TaxRecord, error)
	InsertTaxEstimate(ctx context.Context, orgID uuid.UUID, estimate TaxEstimateRecord) error
	MarkTaxPaid(ctx context.Context, orgID uuid.UUID, payment TaxPaymentRecord) (bool, error)
}

type TaxEstimateRecord struct {
	Month                                       time.Time
	Revenue, CumulativeBefore, TaxableBase, Tax int64
	EntryID                                     uuid.UUID
	At                                          time.Time
}

type TaxPaymentRecord struct {
	Month, PaidOn, At time.Time
	Amount            int64
	NTPN              string
	EntryID           uuid.UUID
}

type TaxPaymentInput struct {
	Month, PaidOn time.Time
	Amount        int64
	NTPN          string
	CashAccount   string
}

func (s *Service) TaxYear(ctx context.Context, actor Actor, year int) (domain.TaxYear, error) {
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, actor)
	if err != nil {
		return domain.TaxYear{Year: year, Months: []domain.TaxMonth{}}, err
	}
	return s.taxYearOf(ctx, repo, book, year)
}

func (s *Service) taxYearOf(ctx context.Context, repo Repository, book Book, year int) (domain.TaxYear, error) {
	from := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(year, time.December, 1, 0, 0, 0, 0, time.UTC)
	revenues, err := monthlyIncome(ctx, repo, book, Period{From: from, To: monthEnd(to)})
	if err != nil {
		return domain.TaxYear{Year: year, Months: []domain.TaxMonth{}}, err
	}
	records, err := repo.TaxRecords(ctx, book.OrgID, from, to)
	amounts := make([]domain.MonthAmount, 0, len(revenues))
	for _, revenue := range revenues {
		amounts = append(amounts, domain.MonthAmount{Month: revenue.Month, Amount: revenue.Revenue})
	}
	return domain.TaxYearOf(domain.TaxYearInput{
		Form: book.TaxpayerForm, Year: year, CurrentMonth: firstOfMonth(localDate(s.Clock.Now(), book.Zone)),
		Revenues: amounts, Records: records,
	}), err
}

func (s *Service) PostTaxEstimate(ctx context.Context, orgID uuid.UUID, month time.Time) error {
	return s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, found, err := repo.Book(ctx, orgID)
		if err != nil || !found || !domain.IsTaxEligible(book.TaxpayerForm) {
			return err
		}
		taxMonth, err := s.taxMonthOf(ctx, repo, book, firstOfMonth(month))
		if err != nil || taxMonth.Tax == 0 || taxMonth.Status == domain.TaxStatusRunning {
			return err
		}
		_, err = s.ensureEstimate(ctx, repo, book, taxMonth)
		return err
	})
}

func (s *Service) taxMonthOf(ctx context.Context, repo Repository, book Book, month time.Time) (domain.TaxMonth, error) {
	year, err := s.taxYearOf(ctx, repo, book, month.Year())
	if err != nil {
		return domain.TaxMonth{}, err
	}
	for _, row := range year.Months {
		if row.Month.Equal(month) {
			return row, nil
		}
	}
	return domain.TaxMonth{Month: month, Status: domain.TaxStatusRunning}, nil
}

func (s *Service) ensureEstimate(ctx context.Context, repo Repository, book Book, month domain.TaxMonth) (int64, error) {
	if month.Record != nil {
		if month.Record.IsEstimateReversed {
			return 0, nil
		}
		return month.Record.Tax, nil
	}
	label := month.Month.Format(monthLabelLayout)
	entryID, err := s.post(ctx, repo, book, draft{
		orgID: book.OrgID, at: monthEnd(month.Month), kind: domain.KindAuto, sourceType: sourceTaxEstimate,
		sourceID:     uuid.NewSHA1(book.OrgID, []byte(taxSourcePrefix+month.Month.Format(monthKeyLayout))),
		confirmation: domain.SelfRecorded, description: "Perkiraan PPh final " + label,
		lines: domain.TaxEstimateJournal(month.Tax).Lines(),
	})
	if err != nil {
		return 0, err
	}
	return month.Tax, repo.InsertTaxEstimate(ctx, book.OrgID, TaxEstimateRecord{
		Month: month.Month, Revenue: month.Revenue, CumulativeBefore: month.CumulativeBefore, TaxableBase: month.TaxableBase,
		Tax: month.Tax, EntryID: entryID, At: s.Clock.Now(),
	})
}

func (s *Service) RecordTaxPayment(ctx context.Context, actor Actor, input TaxPaymentInput) (uuid.UUID, error) {
	ntpn, err := domain.NTPNOf(input.NTPN)
	if err != nil {
		return uuid.Nil, err
	}
	if input.Amount <= 0 {
		return uuid.Nil, kernel.Invalid("amount", "AMOUNT_RANGE")
	}
	if !domain.IsCashAccount(input.CashAccount) {
		return uuid.Nil, domain.ErrCashAccount
	}
	input.NTPN, input.Month = ntpn, firstOfMonth(input.Month)
	var entryID uuid.UUID
	err = s.Store.InTx(ctx, func(ctx context.Context, repo Repository) error {
		book, chart, err := s.ownChart(ctx, repo, actor)
		if err != nil {
			return err
		}
		month, err := s.payableMonth(ctx, repo, book, input)
		if err != nil {
			return err
		}
		if err := chart.Ensure([]domain.Line{{Account: input.CashAccount, Credit: input.Amount}}); err != nil {
			return err
		}
		entryID, err = s.postTaxPayment(ctx, repo, book, actor, taxPayment{input: input, month: month})
		return err
	})
	return entryID, err
}

func (s *Service) payableMonth(ctx context.Context, repo Repository, book Book, input TaxPaymentInput) (domain.TaxMonth, error) {
	label := input.Month.Format(monthLabelLayout)
	if !domain.IsTaxEligible(book.TaxpayerForm) {
		return domain.TaxMonth{}, ErrTaxNotEligible
	}
	if !domain.PaidOnInRange(input.Month, input.PaidOn, localDate(s.Clock.Now(), book.Zone)) {
		return domain.TaxMonth{}, domain.ErrTaxPaidOn
	}
	month, err := s.taxMonthOf(ctx, repo, book, input.Month)
	switch {
	case err != nil:
		return month, err
	case month.Status == domain.TaxStatusRunning:
		return month, ErrTaxMonthOpen.With("bulan", label)
	case month.Tax == 0:
		return month, ErrTaxNothingDue.With("bulan", label)
	case month.Status == domain.TaxStatusPaid:
		return month, ErrTaxAlreadyPaid.With("bulan", label)
	}
	return month, nil
}

type taxPayment struct {
	input TaxPaymentInput
	month domain.TaxMonth
}

func (s *Service) postTaxPayment(ctx context.Context, repo Repository, book Book, actor Actor, payment taxPayment) (uuid.UUID, error) {
	input := payment.input
	accrued, err := s.ensureEstimate(ctx, repo, book, payment.month)
	if err != nil {
		return uuid.Nil, err
	}
	label := input.Month.Format(monthLabelLayout)
	entryID, err := s.post(ctx, repo, book, draft{
		orgID: book.OrgID, at: input.PaidOn, kind: domain.KindManual, sourceType: sourceTaxPayment, sourceNumber: input.NTPN,
		confirmation: domain.SelfRecorded, description: "Setor PPh final " + label, createdBy: &actor.UserID,
		lines: domain.TaxPaymentJournal(accrued, input.Amount, input.CashAccount).Lines(),
	})
	if err != nil {
		return uuid.Nil, err
	}
	isMarked, err := repo.MarkTaxPaid(ctx, book.OrgID, TaxPaymentRecord{
		Month: input.Month, PaidOn: input.PaidOn, At: s.Clock.Now(), Amount: input.Amount, NTPN: input.NTPN, EntryID: entryID,
	})
	if err == nil && !isMarked {
		return uuid.Nil, ErrTaxAlreadyPaid.With("bulan", label)
	}
	return entryID, err
}
