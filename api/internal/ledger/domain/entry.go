package domain

import (
	"sort"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	KindAuto         = "AUTO"
	KindManual       = "MANUAL"
	KindOpening      = "OPENING"
	KindReversal     = "REVERSAL"
	KindDepreciation = "DEPRECIATION"

	SelfRecorded          = "SELF_RECORDED"
	CounterpartyConfirmed = "COUNTERPARTY_CONFIRMED"

	minimumLines = 2
)

var (
	ErrUnbalanced     = kernel.Rule("JOURNAL_UNBALANCED")
	ErrPeriodLocked   = kernel.Rule("PERIOD_LOCKED")
	ErrUnknownAccount = kernel.Invalid("account", "ACCOUNT_UNKNOWN")
)

type Line struct {
	Account string
	Debit   int64
	Credit  int64
	Tag     string
}

func Validate(lines []Line) error {
	var debit, credit int64
	for _, line := range lines {
		if !isOneSided(line) {
			return unbalanced(debit, credit)
		}
		debit += line.Debit
		credit += line.Credit
	}
	if len(lines) < minimumLines || debit != credit {
		return unbalanced(debit, credit)
	}
	return nil
}

func isOneSided(line Line) bool {
	return (line.Debit > 0 && line.Credit == 0) || (line.Credit > 0 && line.Debit == 0)
}

func unbalanced(debit, credit int64) error {
	return ErrUnbalanced.With("debit", kernel.FormatRupiah(debit)).With("kredit", kernel.FormatRupiah(credit))
}

func Reverse(lines []Line) []Line {
	reversed := make([]Line, 0, len(lines))
	for _, line := range lines {
		reversed = append(reversed, Line{Account: line.Account, Debit: line.Credit, Credit: line.Debit, Tag: line.Tag})
	}
	return reversed
}

type Builder struct {
	amounts map[builderKey]int64
}

type builderKey struct {
	account string
	tag     string
}

func NewBuilder() *Builder {
	return &Builder{amounts: map[builderKey]int64{}}
}

func (b *Builder) Debit(account string, amount int64, tag string) *Builder {
	b.amounts[builderKey{account, tag}] += amount
	return b
}

func (b *Builder) Credit(account string, amount int64, tag string) *Builder {
	b.amounts[builderKey{account, tag}] -= amount
	return b
}

func (b *Builder) Move(debit, credit string, amount int64, tag string) *Builder {
	return b.Debit(debit, amount, tag).Credit(credit, amount, tag)
}

func (b *Builder) Lines() []Line {
	lines := make([]Line, 0, len(b.amounts))
	for key, amount := range b.amounts {
		switch {
		case amount > 0:
			lines = append(lines, Line{Account: key.account, Debit: amount, Tag: key.tag})
		case amount < 0:
			lines = append(lines, Line{Account: key.account, Credit: -amount, Tag: key.tag})
		}
	}
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].Debit > 0 != (lines[j].Debit > 0) {
			return lines[i].Debit > 0
		}
		return lines[i].Account+lines[i].Tag < lines[j].Account+lines[j].Tag
	})
	return lines
}

func (b *Builder) IsEmpty() bool {
	for _, amount := range b.amounts {
		if amount != 0 {
			return false
		}
	}
	return true
}

func (b *Builder) Reversed() *Builder {
	reversed := NewBuilder()
	for key, amount := range b.amounts {
		reversed.amounts[key] = -amount
	}
	return reversed
}
