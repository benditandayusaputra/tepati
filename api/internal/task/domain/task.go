package domain

import "strings"

const (
	GroupApproval = "Perlu persetujuan Anda"
	GroupMoney    = "Uang"
	GroupDelivery = "Antar dan jadwal"
	GroupWaiting  = "Menunggu pihak lain"
)

type Kind struct {
	Group       string
	Title       string
	Consequence string
	LinkPrefix  string
	LinkSuffix  string
	IsWaiting   bool
}

var kinds = map[string]Kind{
	"DROP_REVIEW":            {GroupApproval, "Periksa Titipan Masuk {no}", "Dianggap sesuai", "/app/titipan/", "", false},
	"DROP_WAITING":           {GroupWaiting, "Titipan Masuk {no} menunggu mitra", "Dianggap sesuai", "/app/titipan/", "", true},
	"RECEIPT_NEEDED":         {GroupApproval, "Isi bukti terima Surat Jalan {no}", "Dianggap diterima", "/app/titipan/", "/terima", false},
	"MARK_ARRIVAL":           {GroupDelivery, "Tandai tiba atau batalkan Surat Jalan {no}", "Batal otomatis", "/app/titipan/", "", false},
	"COUNT_REVIEW":           {GroupApproval, "Periksa Hitung Sisa {no}", "Dianggap sesuai", "/app/hitung/", "", false},
	"COUNT_WAITING":          {GroupWaiting, "Hitung Sisa {no} menunggu mitra", "Dianggap sesuai", "/app/hitung/", "", true},
	"PROPOSAL_REPLY":         {GroupApproval, "Tanggapi ajuan {no}", "Ajuan kedaluwarsa", "/app/ajuan/", "", false},
	"PROPOSAL_WAITING":       {GroupWaiting, "Ajuan {no} menunggu tanggapan", "Ajuan kedaluwarsa", "/app/ajuan/", "", true},
	"PAYMENT_REVIEW":         {GroupMoney, "Konfirmasi pembayaran Setoran {no}", "Dianggap diterima", "/app/setoran/", "", false},
	"PAYMENT_WAITING":        {GroupWaiting, "Pembayaran Setoran {no} menunggu konfirmasi", "Dianggap diterima", "/app/setoran/", "", true},
	"SETTLEMENT_PAY":         {GroupMoney, "Bayar Setoran {no}", "Lewat jatuh tempo", "/app/setoran/", "", false},
	"DISPUTE_RESPOND":        {GroupApproval, "Tanggapi sanggahan {no}", "Usulan pihak lain bisa berlaku", "/app/sanggahan/", "", false},
	"DISPUTE_WAITING":        {GroupWaiting, "Sanggahan {no} menunggu tanggapan", "Usulan Anda bisa berlaku", "/app/sanggahan/", "", true},
	"DISPUTE_ESCALATED":      {GroupApproval, "Selesaikan sanggahan {no}", "Catatan asli berlaku", "/app/sanggahan/", "", false},
	"PLAN_ANSWER":            {GroupDelivery, "Jawab rencana antar {no}", "Rencana belum dijawab", "/app/antar/", "", false},
	"PLAN_PROPOSAL_REPLY":    {GroupDelivery, "Tanggapi usulan jam {no}", "Rencana batal", "/app/antar/", "", false},
	"FAILED_DELIVERY_REVIEW": {GroupMoney, "Periksa catatan {no}", "Biaya antar gagal berlaku", "/app/antar/gagal/", "", false},
}

func KindOf(code string) (Kind, bool) {
	kind, found := kinds[code]
	return kind, found
}

func (k Kind) TitleFor(number string) string {
	return strings.ReplaceAll(k.Title, "{no}", number)
}

func (k Kind) LinkFor(subjectID string) string {
	return k.LinkPrefix + subjectID + k.LinkSuffix
}
