package demo

import (
	"fmt"
	"time"

	ledgerdomain "github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	ledgerusecase "github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

const (
	utilitiesAccount = "6105"
	wagesAccount     = "6106"
	deliveryAccount  = "6104"
	monthRunMinute   = 30
	closingDay       = 5
	taxPaymentDay    = 10
	noonMinute       = 12 * 60
	statementLead    = 3 * time.Hour
	sampleNTPN       = "0412A7C3D9E1F2B5"
	statementNote    = "Laporan bulan lalu untuk pengajuan pinjaman modal usaha."
)

type monthlyEntry struct {
	day     int
	kind    string
	account string
	amount  int64
	note    string
}

var (
	bakerMonth = []monthlyEntry{
		{3, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 350_000, "Penjualan roti di pasar pagi"},
		{5, ledgerusecase.QuickMoneyOut, utilitiesAccount, 220_000, "Bayar listrik dan gas dapur"},
		{10, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 420_000, "Penjualan roti di pasar pagi"},
		{12, ledgerusecase.QuickMoneyOut, deliveryAccount, 150_000, "Bensin motor antar"},
		{17, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 380_000, "Penjualan roti di pasar pagi"},
		{24, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 400_000, "Penjualan roti di pasar pagi"},
		{25, ledgerusecase.QuickMoneyOut, wagesAccount, 600_000, "Upah pembantu produksi"},
	}
	storeMonth = []monthlyEntry{
		{4, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 2_800_000, "Penjualan langsung warung"},
		{6, ledgerusecase.QuickMoneyOut, utilitiesAccount, 260_000, "Bayar listrik warung"},
		{18, ledgerusecase.QuickMoneyIn, ledgerdomain.DirectSales, 3_100_000, "Penjualan langsung warung"},
	}
)

func (s *seeder) keepMonthlyBooks() error {
	first := s.firstMonth()
	for month := first; !month.After(s.currentMonth()); month = month.AddDate(0, 1, 0) {
		if err := s.recordMonth(month); err != nil {
			return err
		}
		if month.Equal(first) {
			if err := s.closeFirstMonth(month); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *seeder) recordMonth(month time.Time) error {
	for _, entry := range bakerMonth {
		if err := s.postQuick(s.cast.consignor, month, entry); err != nil {
			return err
		}
	}
	for _, entry := range storeMonth {
		if err := s.postQuick(s.cast.store, month, entry); err != nil {
			return err
		}
	}
	return nil
}

func (s *seeder) postQuick(owner member, month time.Time, entry monthlyEntry) error {
	at := s.monthAt(month, entry.day, noonMinute)
	if !at.Before(s.Today) {
		return nil
	}
	s.Clock.Set(at)
	_, err := s.Services.Ledger.PostQuick(s.ctx, s.ledgerActor(owner), ledgerusecase.QuickInput{
		Type: entry.kind, Amount: entry.amount, Date: at, Description: entry.note, Account: entry.account, CashAccount: ledgerdomain.Cash,
	})
	if err != nil {
		return fmt.Errorf("quick entry %s: %w", entry.note, err)
	}
	return nil
}

func (s *seeder) closeFirstMonth(month time.Time) error {
	next := month.AddDate(0, 1, 0)
	if err := s.runMonthEnd(month); err != nil {
		return err
	}
	s.Clock.Set(s.monthAt(next, closingDay, noonMinute))
	for _, owner := range []member{s.cast.consignor, s.cast.store} {
		if err := s.Services.Ledger.ClosePeriod(s.ctx, s.ledgerActor(owner), s.dateOf(month)); err != nil {
			return fmt.Errorf("close period: %w", err)
		}
	}
	s.Clock.Set(s.monthAt(next, taxPaymentDay, noonMinute))
	return s.payTax(month)
}

func (s *seeder) runMonthEnd(month time.Time) error {
	s.Clock.Set(s.monthAt(month.AddDate(0, 1, 0), 1, monthRunMinute))
	for _, owner := range []member{s.cast.consignor, s.cast.store, s.cast.jastiper} {
		if err := s.Services.Ledger.PostDepreciation(s.ctx, owner.orgID, s.dateOf(month)); err != nil {
			return fmt.Errorf("post depreciation: %w", err)
		}
		if err := s.Services.Ledger.PostTaxEstimate(s.ctx, owner.orgID, s.dateOf(month)); err != nil {
			return fmt.Errorf("post tax estimate: %w", err)
		}
	}
	return nil
}

func (s *seeder) payTax(month time.Time) error {
	baker := s.ledgerActor(s.cast.consignor)
	year, err := s.Services.Ledger.TaxYear(s.ctx, baker, month.Year())
	if err != nil {
		return fmt.Errorf("tax year: %w", err)
	}
	for _, row := range year.Months {
		if !row.Month.Equal(s.dateOf(month)) || row.Tax == 0 {
			continue
		}
		_, err = s.Services.Ledger.RecordTaxPayment(s.ctx, baker, ledgerusecase.TaxPaymentInput{
			Month: row.Month, PaidOn: s.dateOf(s.Clock.Now()), Amount: row.Tax, NTPN: sampleNTPN, CashAccount: ledgerdomain.Cash,
		})
		if err != nil {
			return fmt.Errorf("record tax payment: %w", err)
		}
	}
	return nil
}

func (s *seeder) closeEndedMonths() error {
	current := s.currentMonth()
	last := current
	for month := s.firstMonth(); month.Before(current); month = month.AddDate(0, 1, 0) {
		if err := s.runMonthEnd(month); err != nil {
			return err
		}
		last = month
	}
	s.Clock.Set(s.Today.Add(-statementLead))
	from := s.dateOf(last)
	_, err := s.Services.Ledger.IssueStatement(s.ctx, s.ledgerSigner(s.cast.consignor), ledgerusecase.StatementInput{
		Period: ledgerusecase.Period{From: from, To: from.AddDate(0, 1, -1)}, Notes: statementNote,
	})
	if err != nil {
		return fmt.Errorf("issue statement: %w", err)
	}
	return nil
}

func (s *seeder) ledgerSigner(owner member) ledgerusecase.Signer {
	return ledgerusecase.Signer{UserID: owner.userID, IsVerified: true, HasFreshStepUp: true, StepUpMethod: passwordStepUp}
}
