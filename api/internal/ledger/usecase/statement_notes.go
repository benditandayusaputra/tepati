package usecase

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
	"github.com/benditandayusaputra/tepati/api/internal/ledger/domain"
)

const (
	notesHeading     = "Catatan atas Laporan Keuangan"
	minStatementNote = 20
	maxStatementNote = 1000
	noEventsAfter    = "Tidak ada peristiwa penting setelah tanggal laporan."
	noParty          = "Tanpa mitra atau pesanan"
	noneListed       = "tidak ada"
	itemSeparator    = "; "
)

var ErrNoteLength = kernel.Invalid("notes", "NOTE_LENGTH")

func statementNote(raw string) (string, error) {
	note := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(note)
	if length != 0 && (length < minStatementNote || length > maxStatementNote) {
		return "", ErrNoteLength
	}
	return note, nil
}

func notesSection(notes domain.Notes, extra string) StatementSection {
	general := notes.General
	lines := []string{
		fmt.Sprintf("1. Umum: %s, %s, %s, %s. Pembukuan di Tepati sejak %s.", general.Name, strings.ToLower(general.FormLabel),
			general.Address, strings.ToLower(general.Activity), general.StartedOn.Format(statementDateLayout)),
		"2. " + notes.Statement,
		"3. " + notes.Basis,
		"4. " + strings.Join(notes.Policies, " "),
		"5a. Kas dan bank: " + listOr(cashItems(notes.Cash)) + ".",
		"5b. Piutang: " + listOr(agingItems(notes.Receivables)) + ".",
		"5c. Persediaan: " + listOr(inventoryItems(notes.Inventory)) + ".",
		"5d. Aset tetap: " + fixedAssetText(notes.FixedAssets),
		"5e. Utang: " + listOr(agingItems(notes.Payables)) + ".",
	}
	if len(notes.Deposits) > 0 {
		lines = append(lines, "5f. Titipan dana pemesan: "+listOr(depositItems(notes.Deposits))+".")
	}
	if len(notes.Consigned) > 0 {
		lines = append(lines, "6. Barang titipan pihak lain: "+listOr(consignedItems(notes.Consigned))+".")
	}
	if extra == "" {
		extra = noEventsAfter
	}
	lines = append(lines, "7. Rasio terkonfirmasi "+ratioLabel(notes.ConfirmedRatio)+" dari pendapatan usaha berasal dari catatan yang disetujui pihak lawan.",
		"8. "+extra)
	return StatementSection{Heading: notesHeading, Lines: lines}
}

func listOr(items []string) string {
	if len(items) == 0 {
		return noneListed
	}
	return strings.Join(items, itemSeparator)
}

func cashItems(rows []domain.Row) []string {
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		items = append(items, row.Name+" "+kernel.FormatRupiah(row.Amount))
	}
	return items
}

func agingItems(accounts []domain.AgingAccount) []string {
	items := []string{}
	labels := bucketLabels()
	for _, account := range accounts {
		for _, party := range account.Parties {
			name := party.Name
			if party.Kind == domain.PartyNone {
				name = noParty
			}
			items = append(items, fmt.Sprintf("%s %s (%s)", name, kernel.FormatRupiah(party.Total), bucketText(party.Buckets, labels)))
		}
	}
	return items
}

func bucketText(buckets []int64, labels []string) string {
	parts := []string{}
	for index, amount := range buckets {
		if amount != 0 {
			parts = append(parts, labels[index]+" "+kernel.FormatRupiah(amount))
		}
	}
	return strings.Join(parts, itemSeparator)
}

func bucketLabels() []string {
	days := domain.AgingBucketDays()
	labels := make([]string, 0, len(days)+1)
	var from int64
	for _, limit := range days {
		labels = append(labels, fmt.Sprintf("%d sampai %d hari", from, limit))
		from = limit + 1
	}
	return append(labels, fmt.Sprintf("lebih dari %d hari", days[len(days)-1]))
}

func inventoryItems(rows []domain.InventoryRow) []string {
	items := make([]string, 0, len(rows))
	for _, row := range rows {
		name := row.Name
		if row.Location != "" {
			name += " di " + row.Location
		}
		items = append(items, name+" "+kernel.FormatRupiah(row.Amount))
	}
	return items
}

func fixedAssetText(movement domain.FixedAssetMovement) string {
	items := make([]string, 0, len(movement.Rows))
	for _, row := range movement.Rows {
		items = append(items, fmt.Sprintf("%s saldo awal %s, tambah %s, kurang %s, saldo akhir %s", row.Name,
			kernel.FormatRupiah(row.Opening), kernel.FormatRupiah(row.Additions), kernel.FormatRupiah(row.Disposals), kernel.FormatRupiah(row.Closing)))
	}
	return listOr(items) + ". Akumulasi penyusutan " + kernel.FormatRupiah(movement.Accumulated.Closing) +
		". Nilai buku " + kernel.FormatRupiah(movement.BookValue) + "."
}

func depositItems(sessions []domain.SessionAmount) []string {
	items := make([]string, 0, len(sessions))
	for _, session := range sessions {
		label := session.Code
		if label == "" {
			label = session.Title
		}
		items = append(items, label+" "+kernel.FormatRupiah(session.Amount))
	}
	return items
}

func consignedItems(goods []domain.ConsignedGoods) []string {
	items := make([]string, 0, len(goods))
	for _, row := range goods {
		items = append(items, fmt.Sprintf("%s %d unit, nilai jual %s", row.ConsignorName, row.Units, kernel.FormatRupiah(row.RetailValue)))
	}
	return items
}
