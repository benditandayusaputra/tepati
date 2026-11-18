package domain

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const inventoryPrefix = "130"

type NotesBook struct {
	Name, Address, TaxpayerForm, Method string
	Role                                Role
	StartedOn                           time.Time
}

type PartnerAmount struct {
	Name   string
	Amount int64
}

type SessionAmount struct {
	Code, Title string
	Amount      int64
}

type ConsignedGoods struct {
	ConsignorName      string
	Units, RetailValue int64
}

type InventoryRow struct {
	Code, Name, Location string
	Amount               int64
}

type AssetCostRow struct {
	Code, Name                             string
	Opening, Additions, Disposals, Closing int64
}

type AccumulatedMovement struct {
	Opening, Depreciation, Released, Closing int64
}

type FixedAssetMovement struct {
	Rows        []AssetCostRow
	Accumulated AccumulatedMovement
	BookValue   int64
}

type NotesGeneral struct {
	Name, FormLabel, Address, Activity string
	StartedOn                          time.Time
}

type NotesInput struct {
	Book                     NotesBook
	Chart                    Chart
	Before, InPeriod, ToDate []AccountBalance
	Receivables, Payables    []AgingAccount
	StoreInventory           []PartnerAmount
	Deposits                 []SessionAmount
	Consigned                []ConsignedGoods
	ConfirmedRatio           int64
}

type Notes struct {
	General          NotesGeneral
	Statement, Basis string
	Policies         []string
	Cash             []Row
	Receivables      []AgingAccount
	Inventory        []InventoryRow
	FixedAssets      FixedAssetMovement
	Payables         []AgingAccount
	Deposits         []SessionAmount
	Consigned        []ConsignedGoods
	ConfirmedRatio   int64
}

func NotesOf(input NotesInput) Notes {
	book := input.Book
	toDate := sumsByParent(input.ToDate)
	notes := Notes{
		General: NotesGeneral{
			Name: book.Name, FormLabel: formLabels[book.TaxpayerForm], Address: book.Address,
			Activity: roleActivities[book.Role], StartedOn: book.StartedOn,
		},
		Statement: notesStatement, Basis: notesBasis, Policies: PoliciesFor(book.Role, book.Method),
		Cash: cashRows(input.Chart, input.ToDate), Receivables: input.Receivables, Payables: input.Payables,
		Inventory:   inventoryRows(input.Chart, toDate, input.StoreInventory),
		FixedAssets: fixedAssetMovement(input.Chart, input), ConfirmedRatio: input.ConfirmedRatio,
		Deposits: []SessionAmount{}, Consigned: []ConsignedGoods{},
	}
	if book.Role == RoleJastiper {
		notes.Deposits = depositRows(input.Deposits, -toDate[BuyerDeposits].Net())
	}
	if book.Role == RoleStore {
		notes.Consigned = append(notes.Consigned, input.Consigned...)
	}
	return notes
}

func PoliciesFor(role Role, method string) []string {
	policies := make([]string, 0, len(commonPolicies)+len(rolePolicies[role]))
	for _, policy := range commonPolicies {
		if policy == assetPolicy {
			policy = fmt.Sprintf(assetPolicy, methodLabels[method])
		}
		policies = append(policies, policy)
	}
	return append(policies, rolePolicies[role]...)
}

func sumsByParent(balances []AccountBalance) map[string]AccountBalance {
	sums := map[string]AccountBalance{}
	for _, balance := range balances {
		parent := ParentCode(balance.Code)
		sum := sums[parent]
		sum.Code, sum.Debit, sum.Credit = parent, sum.Debit+balance.Debit, sum.Credit+balance.Credit
		sums[parent] = sum
	}
	return sums
}

func cashRows(chart Chart, balances []AccountBalance) []Row {
	rows := []Row{}
	for _, balance := range balances {
		if IsCashAccount(balance.Code) && balance.Net() != 0 {
			rows = append(rows, Row{Code: balance.Code, Name: chart.Name(balance.Code), Amount: balance.Net()})
		}
	}
	return rows
}

func inventoryRows(chart Chart, toDate map[string]AccountBalance, atStores []PartnerAmount) []InventoryRow {
	rows := []InventoryRow{}
	for _, code := range sortedCodes(toDate, func(code string) bool { return strings.HasPrefix(code, inventoryPrefix) }) {
		amount := toDate[code].Net()
		switch {
		case amount == 0:
			continue
		case code == GoodsAtStores:
			rows = append(rows, storeInventoryRows(chart, amount, atStores)...)
		default:
			rows = append(rows, InventoryRow{Code: code, Name: chart.Name(code), Amount: amount})
		}
	}
	return rows
}

func storeInventoryRows(chart Chart, balance int64, atStores []PartnerAmount) []InventoryRow {
	rows := []InventoryRow{}
	name := chart.Name(GoodsAtStores)
	remainder := balance
	for _, store := range atStores {
		rows = append(rows, InventoryRow{Code: GoodsAtStores, Name: name, Location: store.Name, Amount: store.Amount})
		remainder -= store.Amount
	}
	if remainder != 0 {
		rows = append(rows, InventoryRow{Code: GoodsAtStores, Name: name, Location: withoutPartner, Amount: remainder})
	}
	return rows
}

func sortedCodes(sums map[string]AccountBalance, keep func(string) bool) []string {
	codes := []string{}
	for code := range sums {
		if keep(code) {
			codes = append(codes, code)
		}
	}
	sort.Strings(codes)
	return codes
}

func fixedAssetMovement(chart Chart, input NotesInput) FixedAssetMovement {
	before, during, after := sumsByParent(input.Before), sumsByParent(input.InPeriod), sumsByParent(input.ToDate)
	movement := FixedAssetMovement{Rows: []AssetCostRow{}}
	isFixed := func(code string) bool { return groupOf(code) == GroupFixedAsset }
	for _, code := range sortedCodes(mergedSums(before, during, after), isFixed) {
		row := AssetCostRow{
			Code: code, Name: chart.Name(code), Opening: before[code].Net(), Additions: during[code].Debit,
			Disposals: during[code].Credit, Closing: after[code].Net(),
		}
		if row == (AssetCostRow{Code: code, Name: row.Name}) {
			continue
		}
		movement.Rows = append(movement.Rows, row)
		movement.BookValue += row.Closing
	}
	movement.Accumulated = AccumulatedMovement{
		Opening: -before[AccumDepreciation].Net(), Depreciation: during[AccumDepreciation].Credit,
		Released: during[AccumDepreciation].Debit, Closing: -after[AccumDepreciation].Net(),
	}
	movement.BookValue -= movement.Accumulated.Closing
	return movement
}

func mergedSums(groups ...map[string]AccountBalance) map[string]AccountBalance {
	merged := map[string]AccountBalance{}
	for _, group := range groups {
		for code, sum := range group {
			merged[code] = sum
		}
	}
	return merged
}

func depositRows(sessions []SessionAmount, balance int64) []SessionAmount {
	rows := append([]SessionAmount{}, sessions...)
	remainder := balance
	for _, session := range sessions {
		remainder -= session.Amount
	}
	if remainder != 0 {
		rows = append(rows, SessionAmount{Title: withoutSession, Amount: remainder})
	}
	return rows
}
