package domain

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	subaccountSeparator = "."
	maxSubaccounts      = 99
	subaccountFormat    = "%s.%02d"
	minAccountName      = 2
	maxAccountName      = 80
)

var (
	ErrAccountInactive   = kernel.Invalid("account", "ACCOUNT_INACTIVE")
	ErrAccountNameLength = kernel.Invalid("name", "ACCOUNT_NAME_LENGTH")
	ErrCashAccount       = kernel.Invalid("cash_account", "CASH_ACCOUNT_INVALID")
	ErrSubaccountLimit   = kernel.Rule("SUBACCOUNT_LIMIT")
	ErrSystemAccount     = kernel.Rule("ACCOUNT_SYSTEM")
	ErrAccountHasBalance = kernel.Rule("ACCOUNT_HAS_BALANCE")
)

func ParentCode(code string) string {
	parent, _, _ := strings.Cut(code, subaccountSeparator)
	return parent
}

func BelongsTo(code, account string) bool {
	return code == account || ParentCode(code) == account
}

func CashAccounts() []string {
	return []string{Cash, Bank}
}

func IsCashAccount(code string) bool {
	parent := ParentCode(code)
	return parent == Cash || parent == Bank
}

func SubaccountCode(parent string, suffix int) (string, error) {
	if suffix > maxSubaccounts {
		return "", ErrSubaccountLimit
	}
	return fmt.Sprintf(subaccountFormat, parent, suffix), nil
}

func AccountName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	length := utf8.RuneCountInString(trimmed)
	if length < minAccountName || length > maxAccountName {
		return "", ErrAccountNameLength
	}
	return trimmed, nil
}

type CustomAccount struct {
	Code, ParentCode, Name string
	IsActive               bool
}

type ChartAccount struct {
	Account
	ParentCode  string
	DefaultName string
	IsSystem    bool
	IsActive    bool
}

type Chart struct {
	accounts []ChartAccount
}

func ChartOf(role Role, custom []CustomAccount) Chart {
	accounts := make([]ChartAccount, 0, len(custom))
	byCode := map[string]int{}
	for _, account := range AccountsFor(role) {
		byCode[account.Code] = len(accounts)
		accounts = append(accounts, ChartAccount{Account: account, DefaultName: account.Name, IsSystem: true, IsActive: true})
	}
	for _, row := range custom {
		accounts = applyCustom(accounts, byCode, row)
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].Code < accounts[j].Code })
	return Chart{accounts: accounts}
}

func applyCustom(accounts []ChartAccount, byCode map[string]int, row CustomAccount) []ChartAccount {
	if row.ParentCode == "" {
		if index, found := byCode[row.Code]; found {
			accounts[index].Name = row.Name
		}
		return accounts
	}
	index, found := byCode[row.ParentCode]
	if !found {
		return accounts
	}
	parent := accounts[index]
	return append(accounts, ChartAccount{
		Account:    Account{Code: row.Code, Name: row.Name, Group: parent.Group},
		ParentCode: row.ParentCode, IsActive: row.IsActive,
	})
}

func (c Chart) Accounts() []ChartAccount {
	return append([]ChartAccount{}, c.accounts...)
}

func (c Chart) Find(code string) (ChartAccount, bool) {
	for _, account := range c.accounts {
		if account.Code == code {
			return account, true
		}
	}
	return ChartAccount{}, false
}

func (c Chart) Name(code string) string {
	if account, found := c.Find(code); found {
		return account.Name
	}
	account, _ := AccountByCode(ParentCode(code))
	return account.Name
}

func (c Chart) Ensure(lines []Line) error {
	for _, line := range lines {
		account, found := c.Find(line.Account)
		if !found {
			return ErrUnknownAccount
		}
		if !account.IsActive {
			return ErrAccountInactive
		}
	}
	return nil
}

func (c Chart) Named(balances []AccountBalance) []AccountBalance {
	named := make([]AccountBalance, 0, len(balances))
	for _, balance := range balances {
		balance.Name = c.Name(balance.Code)
		named = append(named, balance)
	}
	return named
}
