package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

const (
	ExampleQty          = 10
	maxFailedPerMonth   = 4
	confirmWindowHours  = 48
	disputeWindowHours  = 72
	terminationDays     = 7
	cashRoundingRupiahs = 500
)

type Clause struct {
	Heading    string
	Paragraphs []string
}

type AgreementText struct {
	Summary []string
	Clauses []Clause
}

var scheduleLabels = map[string]string{
	ScheduleOnCount: "setiap Hitung Sisa",
	ScheduleDaily:   "setiap hari untuk penjualan sampai pukul %s",
	ScheduleWeekly:  "setiap minggu (Senin sampai Minggu)",
	ScheduleMonthly: "setiap bulan kalender",
}

var rhythmLabels = map[string]string{
	RhythmDaily:     "setiap hari",
	RhythmEachVisit: "setiap kunjungan penitip",
	RhythmWeekly:    "setiap minggu",
}

func BuildAgreementText(terms Terms, items []Item) AgreementText {
	return AgreementText{Summary: summaryOf(terms, items), Clauses: clausesOf(terms, items)}
}

func summaryOf(terms Terms, items []Item) []string {
	shares := make([]string, 0, len(items))
	for _, item := range items {
		perUnit := SharesOf(item, 1)
		shares = append(shares, fmt.Sprintf("%s %s", item.ProductName, kernel.FormatRupiah(perUnit.Consignor)))
	}
	summary := []string{
		"Hak penitip per unit terjual: " + strings.Join(shares, ", ") + ".",
		fmt.Sprintf("Setoran dibuat %s dan dibayar %s.", ScheduleLabel(terms), paymentTermLabel(terms.PaymentTermDays)),
		"Barang tak laku dikembalikan dan tidak dibayar.",
		fmt.Sprintf("Bila Anda diam %d jam, catatan titipan dan Hitung Sisa dianggap sesuai.", confirmWindowHours),
		"Toko memberi kabar paling lambat " + CutoffLabel(terms) + " bila akan tutup.",
		fmt.Sprintf("Biaya antar gagal karena toko %s per kejadian, paling banyak %d kali sebulan.", kernel.FormatRupiah(terms.FailedDeliveryFee), maxFailedPerMonth),
	}
	if standing := StandingLabel(terms); standing != "" {
		summary = append(summary, "Antar tetap "+standing+".")
	}
	return summary
}

func paymentTermLabel(days int) string {
	if days == 0 {
		return "di hari yang sama"
	}
	return fmt.Sprintf("paling lambat %d hari setelah terbit", days)
}

func ScheduleLabel(terms Terms) string {
	if terms.SettlementSchedule != ScheduleDaily || terms.SettlementCutoff == nil {
		return scheduleLabels[terms.SettlementSchedule]
	}
	return fmt.Sprintf(scheduleLabels[ScheduleDaily], kernel.ClockLabel(*terms.SettlementCutoff))
}

func CutoffLabel(terms Terms) string {
	return fmt.Sprintf("H-%d pukul %s", terms.NoticeCutoffDays, kernel.ClockLabel(terms.NoticeCutoffMinutes))
}

func StandingLabel(terms Terms) string {
	if terms.StandingWindow == nil || len(terms.StandingWeekdays) == 0 {
		return ""
	}
	window := fmt.Sprintf("pukul %s sampai %s", kernel.ClockLabel(terms.StandingWindow.Start), kernel.ClockLabel(terms.StandingWindow.End))
	return weekdaysLabel(terms.StandingWeekdays) + " " + window
}

func weekdaysLabel(weekdays []int) string {
	isContiguous := len(weekdays) > 2
	for i := 1; i < len(weekdays); i++ {
		isContiguous = isContiguous && weekdays[i] == weekdays[i-1]+1
	}
	if isContiguous {
		first, last := time.Weekday(weekdays[0]), time.Weekday(weekdays[len(weekdays)-1])
		return kernel.WeekdayName(first) + " sampai " + kernel.WeekdayName(last)
	}
	names := make([]string, 0, len(weekdays))
	for _, weekday := range weekdays {
		names = append(names, kernel.WeekdayName(time.Weekday(weekday)))
	}
	return strings.Join(names, ", ")
}

func clausesOf(terms Terms, items []Item) []Clause {
	return append(operationalClauses(terms, items), legalClauses(terms)...)
}

func operationalClauses(terms Terms, items []Item) []Clause {
	return []Clause{
		{"Pasal 1 Para pihak", []string{"Identitas penitip dan toko tercantum pada bagian para pihak dokumen ini sesuai data saat ditandatangani."}},
		{"Pasal 2 Objek", objectLines(items)},
		{"Pasal 3 Harga dan bagi hasil", priceLines(items)},
		{"Pasal 4 Jam buka dan jadwal antar", scheduleLines(terms)},
		{"Pasal 5 Pemberitahuan tutup", []string{
			"Toko memberi tahu lewat Tepati paling lambat " + CutoffLabel(terms) + " untuk libur terjadwal, dan secepatnya sebelum jam buka untuk tutup darurat.",
			"Pemberitahuan sah bila tercatat di Tepati. Kanal lain hanya pelengkap.",
		}},
		{"Pasal 6 Penyerahan barang dan bukti", []string{
			"Penitip membuat Surat Jalan dengan bukti kirim untuk setiap kiriman yang tidak dicatat toko. Toko mengisi bukti terima saat penitip tidak hadir.",
			"Barang menjadi tanggung jawab toko sejak toko menyatakan menerima. Sebelum itu, termasuk saat dibawa kurir, barang tanggung jawab penitip.",
			fmt.Sprintf("Toko menanggapi dalam %d jam sejak barang tiba, tanpa menghitung hari toko tutup.", confirmWindowHours),
		}},
		{"Pasal 7 Hitung Sisa", []string{
			"Toko menghitung sisa " + rhythmLabels[terms.CountRhythm] + ". Selisih stok tercatat dengan sisa fisik dianggap terjual.",
		}},
		{"Pasal 8 Setoran dan pembayaran", []string{
			fmt.Sprintf("Setoran dibuat %s. Setoran dibayar %s.", ScheduleLabel(terms), paymentTermLabel(terms.PaymentTermDays)),
			"Pembayaran memakai cara bayar penitip yang tercatat, dengan bukti. Pembayaran sebagian diperbolehkan.",
			fmt.Sprintf("Selisih pembayaran tunai sampai %s boleh ditutup penitip. Kompensasi yang berlaku masuk Setoran berikutnya.", kernel.FormatRupiah(cashRoundingRupiahs)),
		}},
	}
}

func legalClauses(terms Terms) []Clause {
	return []Clause{
		{"Pasal 9 Barang tak laku, kedaluwarsa, rusak, hilang", []string{
			"Barang tak laku dan kedaluwarsa dikembalikan dan tidak dibayar. Barang rusak karena produksi atau kemasan ditanggung penitip.",
			"Barang rusak atau hilang di toko dianggap terjual. Toko tidak menjual barang kedaluwarsa.",
			"Penitip menarik barang kedaluwarsa paling lambat 3 hari setelah diberi tahu. Bila tidak, toko boleh memusnahkannya dengan foto bukti dan tidak membayarnya.",
		}},
		{"Pasal 10 Antar gagal", []string{fmt.Sprintf(
			"Bila penitip datang pada jam terima dan toko tutup tanpa pemberitahuan yang cukup, toko membayar biaya antar gagal %s per kejadian, paling banyak %d kali per bulan, lewat Setoran berikutnya. Toko boleh menolak catatan itu dalam %d jam dengan bukti.",
			kernel.FormatRupiah(terms.FailedDeliveryFee), maxFailedPerMonth, disputeWindowHours)}},
		{"Pasal 11 Harga ke pembeli", []string{"Toko menjual dengan harga jual yang disepakati."}},
		{"Pasal 12 Catatan dan bukti", []string{"Catatan di Tepati, termasuk foto bertanda, waktu server, log perjalanan barang, dan segel, disepakati para pihak sebagai bukti pelaksanaan perjanjian ini."}},
		{"Pasal 13 Penolakan dan sanggahan", []string{fmt.Sprintf("Setiap pihak berhak menolak catatan dengan alasan. Batas waktu tanggapan %d jam. Bila tidak sepakat, catatan asli berlaku.", disputeWindowHours)}},
		{"Pasal 14 Perubahan", []string{"Perubahan dibuat lewat Ajuan perubahan menjadi Adendum dan berlaku untuk titipan setelah adendum berlaku."}},
		{"Pasal 15 Jangka waktu dan pengakhiran", []string{fmt.Sprintf("Perjanjian berlaku sampai diakhiri. Pemberitahuan pengakhiran %d hari, atau segera bila disetujui dua pihak.", terminationDays)}},
		{"Pasal 16 Kerahasiaan", []string{"Angka penjualan dan syarat hanya untuk para pihak."}},
		{"Pasal 17 Keadaan kahar", []string{"Kewajiban yang terhalang keadaan kahar ditunda, bukan dihapus. Tutup karena keadaan kahar tidak menimbulkan biaya antar gagal."}},
		{"Pasal 18 Penyelesaian perselisihan", []string{"Musyawarah lewat fitur sanggahan, mediasi tim Tepati yang tidak mengikat, lalu pengadilan negeri tempat toko berada."}},
		{"Pasal 19 Penutup", noteLines(terms)},
	}
}

func objectLines(items []Item) []string {
	lines := make([]string, 0, len(items))
	for _, item := range items {
		shelfLife := "tanpa masa simpan"
		if item.ShelfLifeDays != nil {
			shelfLife = fmt.Sprintf("masa simpan %d hari", *item.ShelfLifeDays)
		}
		lines = append(lines, fmt.Sprintf("%s (%s), satuan %s, %s.", item.ProductName, item.SKU, item.Unit, shelfLife))
	}
	return lines
}

func priceLines(items []Item) []string {
	lines := make([]string, 0, len(items)*2)
	for _, item := range items {
		unit, example := SharesOf(item, 1), SharesOf(item, ExampleQty)
		lines = append(lines,
			fmt.Sprintf("%s: %s, harga jual %s, hak penitip %s dan untung toko %s per unit.",
				item.ProductName, ModelLabel(item), kernel.FormatRupiah(item.RetailPrice), kernel.FormatRupiah(unit.Consignor), kernel.FormatRupiah(unit.Store)),
			fmt.Sprintf("Contoh bila terjual %d: omzet %s, hak penitip %s, untung toko %s.",
				ExampleQty, kernel.FormatRupiah(example.Gross), kernel.FormatRupiah(example.Consignor), kernel.FormatRupiah(example.Store)),
		)
	}
	return lines
}

func ModelLabel(item Item) string {
	if item.PricingModel == ModelCommission && item.CommissionBPS != nil {
		return "komisi " + kernel.PercentLabel(*item.CommissionBPS)
	}
	return "harga setor " + kernel.FormatRupiah(valueOr(item.DepositPrice))
}

func scheduleLines(terms Terms) []string {
	lines := []string{
		"Jam buka dan jam terima toko mengikuti yang tercatat di Tepati saat perjanjian ditandatangani beserta perubahan yang dicatat kemudian.",
		"Rencana antar diajukan penitip dan dijawab toko sebelum batas jawab. Diam toko atas rencana antar bukan persetujuan.",
	}
	if standing := StandingLabel(terms); standing != "" {
		lines = append(lines, "Jadwal antar tetap: "+standing+".")
	}
	return lines
}

func noteLines(terms Terms) []string {
	lines := []string{"Dokumen elektronik ini berlaku sama bagi kedua pihak dan dapat dicek keasliannya lewat kode dokumen."}
	if note := strings.TrimSpace(terms.Note); note != "" {
		lines = append(lines, "Catatan para pihak: "+note)
	}
	return lines
}
