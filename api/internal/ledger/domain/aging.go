package domain

import (
	"sort"
	"strings"
	"time"
)

const (
	agingFirstDays     = 30
	agingSecondDays    = 60
	agingThirdDays     = 90
	hoursPerDay        = 24
	agingBuckets       = 4
	olderBucketsFrom   = 2
	receivablePrefix   = "12"
	payablePrefix      = "2"
	PartyPartner       = "PARTNER"
	PartyOrder         = "ORDER"
	PartyNone          = "NONE"
	jastipSourcePrefix = "JASTIP_"
)

func AgingBucketDays() []int64 {
	return []int64{agingFirstDays, agingSecondDays, agingThirdDays}
}

type PartySource struct {
	Account, PartnershipID, SourceType, SourceNumber string
}

func PartyOf(source PartySource) (key, kind string) {
	switch source.Account {
	case StoreReceivable, CreditAtConsignor, PayableToConsignor, StoreCreditHeld:
		if source.PartnershipID != "" {
			return source.PartnershipID, PartyPartner
		}
	case BuyerReceivable, BuyerDeposits:
		if strings.HasPrefix(source.SourceType, jastipSourcePrefix) {
			return source.SourceNumber, PartyOrder
		}
	}
	return "", PartyNone
}

func ReceivableAccounts(role Role) []string {
	return accountsWithPrefix(role, receivablePrefix)
}

func PayableAccounts(role Role) []string {
	return accountsWithPrefix(role, payablePrefix)
}

func accountsWithPrefix(role Role, prefix string) []string {
	codes := []string{}
	for _, account := range AccountsFor(role) {
		if strings.HasPrefix(account.Code, prefix) {
			codes = append(codes, account.Code)
		}
	}
	return codes
}

type AgingTotals struct {
	Receivables, Payables, ReceivablesOverSecond, PayablesOverSecond int64
}

func AgingTotalsOf(receivables, payables []AgingAccount) AgingTotals {
	totals := AgingTotals{}
	totals.Receivables, totals.ReceivablesOverSecond = sideTotals(receivables)
	totals.Payables, totals.PayablesOverSecond = sideTotals(payables)
	return totals
}

func sideTotals(accounts []AgingAccount) (total, older int64) {
	for _, account := range accounts {
		total += account.Total
		for _, amount := range account.Buckets[olderBucketsFrom:] {
			older += amount
		}
	}
	return total, older
}

type OpenItemLine struct {
	Account, PartyKey, PartyKind string
	Date                         time.Time
	Debit, Credit                int64
}

type AgingParty struct {
	Key, Kind, Name string
	Total           int64
	Buckets         []int64
	OldestDate      *time.Time
}

type AgingAccount struct {
	Code, Name string
	Total      int64
	Buckets    []int64
	Parties    []AgingParty
}

type openItem struct {
	date   time.Time
	amount int64
}

type partyQueue struct {
	account, key, kind string
	items              []openItem
}

func AgeOpenItems(lines []OpenItemLine, asOf time.Time) []AgingAccount {
	queues := []*partyQueue{}
	byKey := map[[2]string]*partyQueue{}
	for _, line := range lines {
		id := [2]string{line.Account, line.PartyKey}
		queue, found := byKey[id]
		if !found {
			queue = &partyQueue{account: line.Account, key: line.PartyKey, kind: line.PartyKind}
			byKey[id] = queue
			queues = append(queues, queue)
		}
		queue.apply(line.Date, increaseOf(line))
	}
	return accountsOf(queues, asOf)
}

func increaseOf(line OpenItemLine) int64 {
	if IsDebitNormal(line.Account) {
		return line.Debit - line.Credit
	}
	return line.Credit - line.Debit
}

func (q *partyQueue) apply(date time.Time, amount int64) {
	if amount > 0 {
		q.push(date, amount)
		return
	}
	q.consume(date, -amount)
}

func (q *partyQueue) push(date time.Time, amount int64) {
	for len(q.items) > 0 && q.items[0].amount < 0 && amount > 0 {
		offset := min(amount, -q.items[0].amount)
		q.items[0].amount += offset
		amount -= offset
		if q.items[0].amount == 0 {
			q.items = q.items[1:]
		}
	}
	if amount > 0 {
		q.items = append(q.items, openItem{date: date, amount: amount})
	}
}

func (q *partyQueue) consume(date time.Time, amount int64) {
	for len(q.items) > 0 && q.items[0].amount > 0 && amount > 0 {
		used := min(amount, q.items[0].amount)
		q.items[0].amount -= used
		amount -= used
		if q.items[0].amount == 0 {
			q.items = q.items[1:]
		}
	}
	if amount > 0 {
		q.items = append(q.items, openItem{date: date, amount: -amount})
	}
}

func accountsOf(queues []*partyQueue, asOf time.Time) []AgingAccount {
	accounts := map[string]*AgingAccount{}
	codes := []string{}
	for _, queue := range queues {
		party, isOpen := queue.party(asOf)
		if !isOpen {
			continue
		}
		account, found := accounts[queue.account]
		if !found {
			account = &AgingAccount{Code: queue.account, Buckets: make([]int64, agingBuckets), Parties: []AgingParty{}}
			accounts[queue.account] = account
			codes = append(codes, queue.account)
		}
		account.add(party)
	}
	sort.Strings(codes)
	result := make([]AgingAccount, 0, len(codes))
	for _, code := range codes {
		sortParties(accounts[code].Parties)
		result = append(result, *accounts[code])
	}
	return result
}

func (q *partyQueue) party(asOf time.Time) (AgingParty, bool) {
	party := AgingParty{Key: q.key, Kind: q.kind, Buckets: make([]int64, agingBuckets)}
	for _, item := range q.items {
		index := 0
		if item.amount > 0 {
			index = bucketOf(asOf, item.date)
			party.OldestDate = oldest(party.OldestDate, item.date)
		}
		party.Buckets[index] += item.amount
		party.Total += item.amount
	}
	return party, len(q.items) > 0
}

func oldest(current *time.Time, date time.Time) *time.Time {
	if current == nil || date.Before(*current) {
		return &date
	}
	return current
}

func bucketOf(asOf, date time.Time) int {
	days := int64(asOf.Sub(date).Hours()) / hoursPerDay
	for index, limit := range AgingBucketDays() {
		if days <= limit {
			return index
		}
	}
	return agingBuckets - 1
}

func (a *AgingAccount) add(party AgingParty) {
	a.Parties = append(a.Parties, party)
	a.Total += party.Total
	for index, amount := range party.Buckets {
		a.Buckets[index] += amount
	}
}

func sortParties(parties []AgingParty) {
	sort.Slice(parties, func(i, j int) bool {
		if parties[i].Total != parties[j].Total {
			return parties[i].Total > parties[j].Total
		}
		return parties[i].Key < parties[j].Key
	})
}
