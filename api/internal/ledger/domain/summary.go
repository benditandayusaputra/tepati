package domain

import "strings"

type BalanceSummary struct {
	Cash, Receivables, Payables int64
}

func BalanceSummaryOf(balances []AccountBalance) BalanceSummary {
	summary := BalanceSummary{Cash: CashBalance(balances)}
	for _, balance := range balances {
		switch {
		case strings.HasPrefix(balance.Code, receivablePrefix):
			summary.Receivables += balance.Net()
		case strings.HasPrefix(balance.Code, payablePrefix):
			summary.Payables -= balance.Net()
		}
	}
	return summary
}
