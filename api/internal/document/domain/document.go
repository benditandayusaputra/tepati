package domain

import (
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"
	"time"
)

type Kind string

const (
	KindConsignmentAgreement   Kind = "CONSIGNMENT_AGREEMENT"
	KindConsignmentAddendum    Kind = "CONSIGNMENT_ADDENDUM"
	KindPartnershipTermination Kind = "PARTNERSHIP_TERMINATION"
	KindJastipSessionTerms     Kind = "JASTIP_SESSION_TERMS"
	KindJastipOrderAgreement   Kind = "JASTIP_ORDER_AGREEMENT"
	KindJastipOrderChange      Kind = "JASTIP_ORDER_CHANGE"
	KindDisputeResolution      Kind = "DISPUTE_RESOLUTION"
	KindFinancialStatement     Kind = "FINANCIAL_STATEMENT"
)

var numberPrefixes = map[Kind]string{
	KindConsignmentAgreement: "PKS", KindConsignmentAddendum: "ADD", KindPartnershipTermination: "BAP",
	KindJastipSessionTerms: "SSJ", KindJastipOrderAgreement: "PPJ", KindJastipOrderChange: "PPP",
	KindDisputeResolution: "BAS", KindFinancialStatement: "LK",
}

var kindLabels = map[Kind]string{
	KindConsignmentAgreement: "Perjanjian Kerja Sama Titip Jual", KindConsignmentAddendum: "Adendum Perjanjian Kerja Sama",
	KindPartnershipTermination: "Berita Acara Pengakhiran Kemitraan", KindJastipSessionTerms: "Syarat Sesi Jastip",
	KindJastipOrderAgreement: "Perjanjian Pesanan Jastip", KindJastipOrderChange: "Perubahan Pesanan",
	KindDisputeResolution: "Berita Acara Penyelesaian Sanggahan", KindFinancialStatement: "Laporan Keuangan",
}

const (
	NumberDigits     = 5
	NumberingZone    = "Asia/Jakarta"
	verifyCodeBytes  = 10
	verifyCodeGroup  = 4
	minSummaryPoints = 5
	maxSummaryPoints = 8
)

func (k Kind) NumberPrefix() (string, bool) {
	prefix, found := numberPrefixes[k]
	return prefix, found
}

func (k Kind) Label() string {
	return kindLabels[k]
}

type Status string

const (
	StatusOffered   Status = "OFFERED"
	StatusEffective Status = "EFFECTIVE"
	StatusVoid      Status = "VOID"
	StatusEnded     Status = "ENDED"
	StatusExpired   Status = "EXPIRED"
)

type SignatureMethod string

const (
	MethodPasswordStepUp SignatureMethod = "PASSWORD_STEP_UP"
	MethodPasskeyStepUp  SignatureMethod = "PASSKEY_STEP_UP"
)

func SignatureMethodOf(stepUpMethod string) SignatureMethod {
	if stepUpMethod == "PASSKEY" {
		return MethodPasskeyStepUp
	}
	return MethodPasswordStepUp
}

var (
	ErrNotFound         = errors.New("document not found")
	ErrNotOpen          = errors.New("document is not awaiting this signature")
	ErrStepUpRequired   = errors.New("step-up required")
	ErrEmailNotVerified = errors.New("email not verified")
	ErrUnknownKind      = errors.New("unknown document kind")
	ErrForbiddenClause  = errors.New("template contains a forbidden clause")
)

type FieldError struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldError
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("validation failed: %v", e.Fields)
}

func DocumentHash(offerHash, acceptanceHash []byte) []byte {
	sum := sha256.Sum256(append(append([]byte{}, offerHash...), acceptanceHash...))
	return sum[:]
}

var verifyEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

func FormatVerifyCode(random []byte) string {
	raw := verifyEncoding.EncodeToString(random[:verifyCodeBytes])
	groups := make([]string, 0, len(raw)/verifyCodeGroup)
	for start := 0; start < len(raw); start += verifyCodeGroup {
		groups = append(groups, raw[start:start+verifyCodeGroup])
	}
	return strings.Join(groups, "-")
}

func VerifyCodeBytes() int {
	return verifyCodeBytes
}

func NormalizeVerifyCode(input string) string {
	cleaned := strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(input)))
	decoded, err := verifyEncoding.DecodeString(cleaned)
	if err != nil || len(decoded) != verifyCodeBytes {
		return ""
	}
	return FormatVerifyCode(decoded)
}

func OfferStatement(orgName string) string {
	return "Saya menyetujui seluruh isi penawaran ini dan menandatanganinya secara elektronik atas nama " + orgName + "."
}

func AcceptanceStatement(orgName string) string {
	return "Saya menerima penawaran ini tanpa perubahan dan menandatanganinya secara elektronik atas nama " + orgName + "."
}

var monthNames = [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

func LocalTimeLabel(at time.Time, zone *time.Location) string {
	local := at.In(zone)
	return fmt.Sprintf("%d %s %d %s %s", local.Day(), monthNames[local.Month()-1], local.Year(), local.Format("15.04"), zoneAbbreviation(zone))
}

func zoneAbbreviation(zone *time.Location) string {
	switch zone.String() {
	case "Asia/Makassar":
		return "WITA"
	case "Asia/Jayapura":
		return "WIT"
	default:
		return "WIB"
	}
}
