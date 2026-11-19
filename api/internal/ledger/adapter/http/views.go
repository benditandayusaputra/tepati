package http

import (
	"time"

	"github.com/google/uuid"

	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/usecase"
)

type bookView struct {
	IsActive       bool   `json:"is_active"`
	Role           string `json:"role"`
	Name           string `json:"name"`
	Timezone       string `json:"timezone"`
	StartedOn      string `json:"started_on,omitempty"`
	TaxpayerForm   string `json:"taxpayer_form,omitempty"`
	Method         string `json:"depreciation_method,omitempty"`
	Capitalization int64  `json:"capitalization_threshold,omitempty"`
	TargetBPS      int    `json:"target_margin_bps,omitempty"`
	Today          string `json:"today"`
}

func optionalDate(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(dateLayout)
	return &formatted
}

func optionalMonth(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format(monthLayout)
	return &formatted
}

func zoneName(book usecase.Book) string {
	if book.Zone == nil {
		return ""
	}
	return book.Zone.String()
}

func bookViewOf(book usecase.Book) bookView {
	return bookView{
		IsActive: true, Role: string(book.Role), Name: book.Name, Timezone: zoneName(book), StartedOn: book.StartedOn.Format(dateLayout),
		TaxpayerForm: book.TaxpayerForm, Method: book.Method, Capitalization: book.Capitalization, TargetBPS: book.TargetBPS,
		Today: book.Today.Format(dateLayout),
	}
}

type lineView struct {
	Account       string `json:"account"`
	AccountName   string `json:"account_name"`
	Debit         int64  `json:"debit"`
	Credit        int64  `json:"credit"`
	PartnershipID string `json:"partnership_id"`
}

type entryView struct {
	ID           uuid.UUID  `json:"id"`
	Number       string     `json:"number"`
	Date         string     `json:"date"`
	Kind         string     `json:"kind"`
	SourceType   string     `json:"source_type"`
	SourceNumber string     `json:"source_number"`
	Confirmation string     `json:"confirmation"`
	Description  string     `json:"description"`
	ReversesID   *uuid.UUID `json:"reverses_id"`
	IsReversed   bool       `json:"is_reversed"`
	Lines        []lineView `json:"lines"`
}

func accountName(code string) string {
	account, _ := domain.AccountByCode(domain.ParentCode(code))
	return account.Name
}

func entryViewOf(entry usecase.EntryView) entryView {
	view := entryView{
		ID: entry.ID, Number: entry.Number, Date: entry.Date.Format(dateLayout), Kind: entry.Kind, SourceType: entry.SourceType,
		SourceNumber: entry.SourceNumber, Confirmation: entry.Confirmation, Description: entry.Description,
		ReversesID: entry.ReversesID, IsReversed: entry.IsReversed, Lines: make([]lineView, 0, len(entry.Lines)),
	}
	for _, line := range entry.Lines {
		view.Lines = append(view.Lines, lineView{Account: line.Account, AccountName: accountName(line.Account), Debit: line.Debit, Credit: line.Credit, PartnershipID: line.Tag})
	}
	return view
}

type profitView struct {
	Sales        int64 `json:"sales"`
	Commission   int64 `json:"commission"`
	COGS         int64 `json:"cogs"`
	Unsold       int64 `json:"unsold"`
	Shrinkage    int64 `json:"shrinkage"`
	Compensation int64 `json:"compensation"`
	Delivery     int64 `json:"delivery"`
	Profit       int64 `json:"profit"`
	MarginPermil int64 `json:"margin_permil"`
}

type partnerView struct {
	PartnershipID uuid.UUID `json:"partnership_id"`
	Name          string    `json:"name"`
	profitView
}

type partnersView struct {
	Partners []partnerView `json:"partners"`
	Total    profitView    `json:"total"`
}

func profitViewOf(profit usecase.PartnerProfit) profitView {
	return profitView{
		Sales: profit.Sales, Commission: profit.Commission, COGS: profit.COGS, Unsold: profit.Unsold, Shrinkage: profit.Shrinkage,
		Compensation: profit.Compensation, Delivery: profit.Delivery, Profit: profit.Profit, MarginPermil: profit.MarginPermil,
	}
}

func partnersViewOf(report usecase.PartnerReport) partnersView {
	view := partnersView{Partners: make([]partnerView, 0, len(report.Partners)), Total: profitViewOf(report.Total)}
	for _, partner := range report.Partners {
		view.Partners = append(view.Partners, partnerView{PartnershipID: partner.PartnershipID, Name: partner.Name, profitView: profitViewOf(partner)})
	}
	return view
}

type rowView struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

func rowsOf(rows []domain.Row) []rowView {
	views := make([]rowView, 0, len(rows))
	for _, row := range rows {
		views = append(views, rowView(row))
	}
	return views
}

type balanceView struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Debit  int64  `json:"debit"`
	Credit int64  `json:"credit"`
}

type trialView struct {
	Rows        []balanceView `json:"rows"`
	TotalDebit  int64         `json:"total_debit"`
	TotalCredit int64         `json:"total_credit"`
}

func trialViewOf(trial domain.TrialBalance) trialView {
	view := trialView{Rows: make([]balanceView, 0, len(trial.Rows)), TotalDebit: trial.TotalDebit, TotalCredit: trial.TotalCredit}
	for _, row := range trial.Rows {
		view.Rows = append(view.Rows, balanceView(row))
	}
	return view
}

type incomeView struct {
	Revenue         []rowView `json:"revenue"`
	TotalRevenue    int64     `json:"total_revenue"`
	COGS            int64     `json:"cogs"`
	GrossProfit     int64     `json:"gross_profit"`
	Expenses        []rowView `json:"expenses"`
	TotalExpenses   int64     `json:"total_expenses"`
	OperatingProfit int64     `json:"operating_profit"`
	Other           []rowView `json:"other"`
	TotalOther      int64     `json:"total_other"`
	ProfitBeforeTax int64     `json:"profit_before_tax"`
	Tax             int64     `json:"tax"`
	NetProfit       int64     `json:"net_profit"`
}

type positionView struct {
	CurrentAssets          []rowView `json:"current_assets"`
	TotalCurrentAssets     int64     `json:"total_current_assets"`
	FixedAssets            []rowView `json:"fixed_assets"`
	TotalFixedAssets       int64     `json:"total_fixed_assets"`
	TotalAssets            int64     `json:"total_assets"`
	Liabilities            []rowView `json:"liabilities"`
	TotalLiabilities       int64     `json:"total_liabilities"`
	Equity                 []rowView `json:"equity"`
	TotalEquity            int64     `json:"total_equity"`
	TotalLiabilitiesEquity int64     `json:"total_liabilities_equity"`
}

type statementsView struct {
	Income         incomeView   `json:"income"`
	Position       positionView `json:"position"`
	Trial          trialView    `json:"trial"`
	ConfirmedRatio int64        `json:"confirmed_ratio_permil"`
	EntryCount     int          `json:"entry_count"`
}

func statementsViewOf(statements usecase.Statements) statementsView {
	income, position := statements.Income, statements.Position
	return statementsView{
		Income: incomeView{
			Revenue: rowsOf(income.Revenue), TotalRevenue: income.TotalRevenue, COGS: income.COGS, GrossProfit: income.GrossProfit,
			Expenses: rowsOf(income.Expenses), TotalExpenses: income.TotalExpenses, OperatingProfit: income.OperatingProfit,
			Other: rowsOf(income.Other), TotalOther: income.TotalOther,
			ProfitBeforeTax: income.ProfitBeforeTax, Tax: income.Tax, NetProfit: income.NetProfit,
		},
		Position: positionView{
			CurrentAssets: rowsOf(position.CurrentAssets), TotalCurrentAssets: position.TotalCurrentAssets,
			FixedAssets: rowsOf(position.FixedAssets), TotalFixedAssets: position.TotalFixedAssets, TotalAssets: position.TotalAssets,
			Liabilities: rowsOf(position.Liabilities), TotalLiabilities: position.TotalLiabilities, Equity: rowsOf(position.Equity),
			TotalEquity: position.TotalEquity, TotalLiabilitiesEquity: position.TotalLiabilitiesEquity,
		},
		Trial: trialViewOf(statements.Trial), ConfirmedRatio: statements.ConfirmedRatio, EntryCount: statements.EntryCount,
	}
}
