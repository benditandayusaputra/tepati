package domain

import (
	"sort"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	ActivityOperating = "OPERATING"
	ActivityInvesting = "INVESTING"
	ActivityFinancing = "FINANCING"
)

var activityOrder = []string{ActivityOperating, ActivityInvesting, ActivityFinancing}

type CashEntryLine struct {
	EntryID string
	Kind    string
	Account string
	Debit   int64
	Credit  int64
}

type CashFlowInput struct {
	Beginning int64
	Lines     []CashEntryLine
}

type CashItem struct {
	Label  string
	Amount int64
}

type CashActivity struct {
	Kind  string
	Items []CashItem
	Total int64
}

type CashFlow struct {
	Beginning  int64
	Activities []CashActivity
	NetChange  int64
	Ending     int64
}

type flowKey struct {
	activity string
	label    string
}

func CashFlowOf(chart Chart, input CashFlowInput) CashFlow {
	flow := CashFlow{Beginning: input.Beginning}
	sums := map[flowKey]int64{}
	for _, entry := range groupEntries(input.Lines) {
		net := cashNet(entry)
		if net == 0 {
			continue
		}
		if entry[0].Kind == KindOpening {
			flow.Beginning += net
			continue
		}
		addShares(chart, sums, entry, net)
	}
	flow.Activities = activitiesOf(sums)
	for _, activity := range flow.Activities {
		flow.NetChange += activity.Total
	}
	flow.Ending = flow.Beginning + flow.NetChange
	return flow
}

func groupEntries(lines []CashEntryLine) [][]CashEntryLine {
	entries := [][]CashEntryLine{}
	for index, line := range lines {
		if index == 0 || lines[index-1].EntryID != line.EntryID {
			entries = append(entries, []CashEntryLine{})
		}
		entries[len(entries)-1] = append(entries[len(entries)-1], line)
	}
	return entries
}

func cashNet(entry []CashEntryLine) int64 {
	var net int64
	for _, line := range entry {
		if IsCashAccount(line.Account) {
			net += line.Debit - line.Credit
		}
	}
	return net
}

func addShares(chart Chart, sums map[flowKey]int64, entry []CashEntryLine, net int64) {
	isInflow := net > 0
	opposite := oppositeLines(entry, isInflow)
	weights := make([]int64, 0, len(opposite))
	for _, line := range opposite {
		weights = append(weights, line.Debit+line.Credit)
	}
	sign := int64(1)
	if !isInflow {
		sign = -1
	}
	for index, share := range allocate(net*sign, weights) {
		account := opposite[index].Account
		key := flowKey{activity: activityOf(account), label: labelOf(chart, account, isInflow)}
		sums[key] += sign * share
	}
}

func oppositeLines(entry []CashEntryLine, isInflow bool) []CashEntryLine {
	lines := []CashEntryLine{}
	for _, line := range entry {
		if IsCashAccount(line.Account) {
			continue
		}
		if (isInflow && line.Credit > 0) || (!isInflow && line.Debit > 0) {
			lines = append(lines, line)
		}
	}
	return lines
}

func allocate(total int64, weights []int64) []int64 {
	var whole int64
	for _, weight := range weights {
		whole += weight
	}
	shares := make([]int64, 0, len(weights))
	if whole == 0 {
		return shares
	}
	var running, previous int64
	for _, weight := range weights {
		running += weight
		cumulative := kernel.RoundHalfUp(total*running, whole)
		shares = append(shares, cumulative-previous)
		previous = cumulative
	}
	return shares
}

func activitiesOf(sums map[flowKey]int64) []CashActivity {
	activities := make([]CashActivity, 0, len(activityOrder))
	for _, kind := range activityOrder {
		activity := CashActivity{Kind: kind, Items: []CashItem{}}
		for key, amount := range sums {
			if key.activity == kind && amount != 0 {
				activity.Items = append(activity.Items, CashItem{Label: key.label, Amount: amount})
				activity.Total += amount
			}
		}
		sortItems(activity.Items)
		activities = append(activities, activity)
	}
	return activities
}

func sortItems(items []CashItem) {
	sort.Slice(items, func(i, j int) bool {
		if (items[i].Amount > 0) != (items[j].Amount > 0) {
			return items[i].Amount > 0
		}
		return items[i].Label < items[j].Label
	})
}

func CashBalance(balances []AccountBalance) int64 {
	var total int64
	for _, balance := range balances {
		if IsCashAccount(balance.Code) {
			total += balance.Net()
		}
	}
	return total
}
