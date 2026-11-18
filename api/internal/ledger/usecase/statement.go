package usecase

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	statementDateLayout = "02/01/2006"
	permilPerPercent    = 10
)

var (
	ErrEmailNotVerified = kernel.Rule("EMAIL_NOT_VERIFIED")
	ErrStepUpRequired   = kernel.Rule("STEP_UP_REQUIRED")
)

type StatementPublisher interface {
	Publish(ctx context.Context, request StatementRequest) (uuid.UUID, error)
}

type Signer struct {
	UserID         uuid.UUID
	IsVerified     bool
	HasFreshStepUp bool
	StepUpMethod   string
	IP             string
	UserAgent      string
}

type StatementRequest struct {
	Signer   Signer
	OrgID    uuid.UUID
	Title    string
	Summary  []string
	Sections []StatementSection
}

type StatementSection struct {
	Heading string
	Lines   []string
}

type StatementInput struct {
	Period Period
	Notes  string
}

func (s *Service) IssueStatement(ctx context.Context, signer Signer, input StatementInput) (uuid.UUID, error) {
	if !signer.IsVerified {
		return uuid.Nil, ErrEmailNotVerified
	}
	if !signer.HasFreshStepUp {
		return uuid.Nil, ErrStepUpRequired
	}
	extra, err := statementNote(input.Notes)
	if err != nil {
		return uuid.Nil, err
	}
	repo := s.Store.Reader()
	book, err := s.ownBook(ctx, repo, Actor{UserID: signer.UserID})
	if err != nil {
		return uuid.Nil, err
	}
	statements, err := s.statementsOf(ctx, repo, book, input.Period)
	if err != nil {
		return uuid.Nil, err
	}
	notes, err := s.notesOf(ctx, repo, book, input.Period)
	if err != nil {
		return uuid.Nil, err
	}
	request := statementRequest(statements, notesSection(notes, extra))
	request.Signer = signer
	return s.Publisher.Publish(ctx, request)
}

func statementRequest(statements Statements, notes StatementSection) StatementRequest {
	period := statements.Period
	return StatementRequest{
		OrgID: statements.Book.OrgID, Title: "Laporan Keuangan " + statements.Book.Name,
		Summary: []string{
			"Periode " + period.From.Format(statementDateLayout) + " sampai " + period.To.Format(statementDateLayout),
			"Pendapatan usaha " + kernel.FormatRupiah(statements.Income.TotalRevenue),
			"Laba bersih " + kernel.FormatRupiah(statements.Income.NetProfit),
			"Jumlah aset " + kernel.FormatRupiah(statements.Position.TotalAssets),
			"Rasio terkonfirmasi " + ratioLabel(statements.ConfirmedRatio),
			fmt.Sprint(statements.EntryCount) + " jurnal dalam periode ini",
		},
		Sections: []StatementSection{incomeSection(statements.Income), positionSection(statements.Position), notes},
	}
}

func ratioLabel(permil int64) string {
	return fmt.Sprintf("%d,%d%%", permil/permilPerPercent, permil%permilPerPercent)
}

func rowLines(rows []domain.Row) []string {
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, row.Name+": "+kernel.FormatRupiah(row.Amount))
	}
	return lines
}

func incomeSection(income domain.IncomeStatement) StatementSection {
	lines := rowLines(income.Revenue)
	lines = append(lines, "Jumlah pendapatan usaha: "+kernel.FormatRupiah(income.TotalRevenue), "Harga pokok penjualan: "+kernel.FormatRupiah(income.COGS),
		"Laba kotor: "+kernel.FormatRupiah(income.GrossProfit))
	lines = append(lines, rowLines(income.Expenses)...)
	lines = append(lines, "Laba usaha: "+kernel.FormatRupiah(income.OperatingProfit))
	lines = append(lines, rowLines(income.Other)...)
	lines = append(lines, "Laba sebelum pajak: "+kernel.FormatRupiah(income.ProfitBeforeTax), "Beban pajak penghasilan: "+kernel.FormatRupiah(income.Tax),
		"Laba bersih: "+kernel.FormatRupiah(income.NetProfit))
	return StatementSection{Heading: "Laporan Laba Rugi", Lines: lines}
}

func positionSection(position domain.FinancialPosition) StatementSection {
	lines := rowLines(position.CurrentAssets)
	lines = append(lines, rowLines(position.FixedAssets)...)
	lines = append(lines, "Jumlah aset: "+kernel.FormatRupiah(position.TotalAssets))
	lines = append(lines, rowLines(position.Liabilities)...)
	lines = append(lines, rowLines(position.Equity)...)
	lines = append(lines, "Jumlah liabilitas dan ekuitas: "+kernel.FormatRupiah(position.TotalLiabilitiesEquity))
	return StatementSection{Heading: "Laporan Posisi Keuangan", Lines: lines}
}
