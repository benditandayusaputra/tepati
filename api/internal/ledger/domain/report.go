package domain

import "strings"

type AccountBalance struct {
	Code   string
	Name   string
	Debit  int64
	Credit int64
}

func (b AccountBalance) Net() int64 {
	return b.Debit - b.Credit
}

type Row struct {
	Code   string
	Name   string
	Amount int64
}

type TrialBalance struct {
	Rows        []AccountBalance
	TotalDebit  int64
	TotalCredit int64
}

func TrialBalanceOf(balances []AccountBalance) TrialBalance {
	report := TrialBalance{Rows: []AccountBalance{}}
	for _, balance := range balances {
		net := balance.Net()
		if net == 0 {
			continue
		}
		row := AccountBalance{Code: balance.Code, Name: balance.Name}
		if net > 0 {
			row.Debit = net
		} else {
			row.Credit = -net
		}
		report.Rows = append(report.Rows, row)
		report.TotalDebit += row.Debit
		report.TotalCredit += row.Credit
	}
	return report
}

type IncomeStatement struct {
	Revenue         []Row
	TotalRevenue    int64
	COGS            int64
	GrossProfit     int64
	Expenses        []Row
	TotalExpenses   int64
	OperatingProfit int64
	Other           []Row
	TotalOther      int64
	ProfitBeforeTax int64
	Tax             int64
	NetProfit       int64
}

func IncomeStatementOf(balances []AccountBalance) IncomeStatement {
	report := IncomeStatement{Revenue: []Row{}, Expenses: []Row{}, Other: []Row{}}
	for _, balance := range balances {
		switch {
		case strings.HasPrefix(balance.Code, "4"):
			report.Revenue = appendRow(report.Revenue, balance, -balance.Net())
			report.TotalRevenue -= balance.Net()
		case strings.HasPrefix(balance.Code, "5"):
			report.COGS += balance.Net()
		case strings.HasPrefix(balance.Code, "6"):
			report.Expenses = appendRow(report.Expenses, balance, balance.Net())
			report.TotalExpenses += balance.Net()
		case strings.HasPrefix(balance.Code, "7"):
			report.Other = appendRow(report.Other, balance, -balance.Net())
			report.TotalOther -= balance.Net()
		case strings.HasPrefix(balance.Code, "8"):
			report.Tax += balance.Net()
		}
	}
	report.GrossProfit = report.TotalRevenue - report.COGS
	report.OperatingProfit = report.GrossProfit - report.TotalExpenses
	report.ProfitBeforeTax = report.OperatingProfit + report.TotalOther
	report.NetProfit = report.ProfitBeforeTax - report.Tax
	return report
}

func appendRow(rows []Row, balance AccountBalance, amount int64) []Row {
	if amount == 0 {
		return rows
	}
	return append(rows, Row{Code: balance.Code, Name: balance.Name, Amount: amount})
}

type FinancialPosition struct {
	CurrentAssets          []Row
	TotalCurrentAssets     int64
	FixedAssets            []Row
	TotalFixedAssets       int64
	TotalAssets            int64
	Liabilities            []Row
	TotalLiabilities       int64
	Equity                 []Row
	TotalEquity            int64
	TotalLiabilitiesEquity int64
}

func FinancialPositionOf(balances []AccountBalance, currentYearProfit int64) FinancialPosition {
	report := FinancialPosition{CurrentAssets: []Row{}, FixedAssets: []Row{}, Liabilities: []Row{}, Equity: []Row{}}
	var allProfit, retained int64
	for _, balance := range balances {
		net := balance.Net()
		switch {
		case balance.Code < "1500":
			report.CurrentAssets = appendRow(report.CurrentAssets, balance, net)
			report.TotalCurrentAssets += net
		case strings.HasPrefix(balance.Code, "1"):
			report.FixedAssets = appendRow(report.FixedAssets, balance, net)
			report.TotalFixedAssets += net
		case strings.HasPrefix(balance.Code, "2"):
			report.Liabilities = appendRow(report.Liabilities, balance, -net)
			report.TotalLiabilities -= net
		case ParentCode(balance.Code) == RetainedEarnings:
			retained -= net
		case strings.HasPrefix(balance.Code, "3"):
			report.Equity = appendRow(report.Equity, balance, -net)
			report.TotalEquity -= net
		default:
			allProfit -= net
		}
	}
	retained += allProfit - currentYearProfit
	report.Equity = append(report.Equity,
		Row{Code: RetainedEarnings, Name: "Saldo laba awal tahun", Amount: retained},
		Row{Code: "", Name: "Laba tahun berjalan", Amount: currentYearProfit})
	report.TotalEquity += retained + currentYearProfit
	report.TotalAssets = report.TotalCurrentAssets + report.TotalFixedAssets
	report.TotalLiabilitiesEquity = report.TotalLiabilities + report.TotalEquity
	return report
}
