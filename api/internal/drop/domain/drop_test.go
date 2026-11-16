package domain

import (
	"slices"
	"testing"
	"time"

	"github.com/benditandayusaputra/tepati/api/internal/kernel"
)

var wib = time.FixedZone("WIB", 7*3600)

func localAt(day, hour, minute int) time.Time {
	return time.Date(2026, 12, day, hour, minute, 0, 0, wib)
}

func receivingDay(day int) Day {
	return Day{
		Date:      localAt(day, 0, 0),
		Open:      []Window{{Start: localAt(day, 6, 0), End: localAt(day, 21, 0)}},
		Receiving: []Window{{Start: localAt(day, 6, 0), End: localAt(day, 9, 0)}},
	}
}

func TestBR_DRP_21_EC_84_WaybillTooEarly(t *testing.T) {
	cases := []struct {
		name        string
		now         time.Time
		isAllowed   bool
		isOutside   bool
		isClosedDay bool
	}{
		{"enam jam sebelum jam terima ditolak", localAt(2, 0, 0), false, false, false},
		{"tepat tiga jam sebelum diizinkan dengan peringatan", localAt(2, 3, 0), true, true, false},
		{"di dalam jam terima", localAt(2, 7, 0), true, false, false},
		{"setelah jam terima diizinkan dengan peringatan", localAt(2, 11, 0), true, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			check := CheckWaybill(tc.now, receivingDay(2))
			if check.Allowed != tc.isAllowed || check.IsOutsideWin != tc.isOutside || check.IsClosed != tc.isClosedDay {
				t.Fatalf("check = %+v", check)
			}
		})
	}
	closed := CheckWaybill(localAt(6, 7, 0), Day{Date: localAt(6, 0, 0), IsClosed: true})
	if !closed.IsClosed || closed.Allowed {
		t.Fatalf("BR-DRP-17 closed day check = %+v", closed)
	}
}

func TestBR_DRP_15_DeemedWindowSkipsClosedDays(t *testing.T) {
	sunday := func(day time.Time) bool { return day.Weekday() == time.Sunday }
	cases := []struct {
		name     string
		start    time.Time
		isClosed func(time.Time) bool
		want     time.Time
	}{
		{"tanpa libur tepat 48 jam", localAt(1, 8, 0), func(time.Time) bool { return false }, localAt(3, 8, 0)},
		{"melewati libur Minggu", localAt(5, 8, 0), sunday, localAt(8, 8, 0)},
		{"melewati libur dua hari", localAt(1, 8, 0), func(day time.Time) bool { return day.Day() == 2 || day.Day() == 3 }, localAt(5, 8, 0)},
		{"tiba pada hari tutup mulai besok", localAt(6, 10, 0), sunday, localAt(9, 0, 0)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DeadlineSkippingClosed(tc.start, ConfirmWindow, wib, tc.isClosed)
			if !got.Equal(tc.want) {
				t.Fatalf("deadline = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestBR_DRP_14_DistanceBuckets(t *testing.T) {
	store := &Point{Latitude: -7.9666, Longitude: 112.6326}
	cases := []struct {
		name string
		at   *Point
		want string
	}{
		{"di depan toko", &Point{Latitude: -7.9667, Longitude: 112.6327}, BucketNear},
		{"sekitar 300 meter", &Point{Latitude: -7.9693, Longitude: 112.6326}, BucketMid},
		{"dua kilometer", &Point{Latitude: -7.9846, Longitude: 112.6326}, BucketFar},
		{"tanpa lokasi", nil, BucketUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DistanceBucket(tc.at, store); got != tc.want {
				t.Fatalf("bucket = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestBR_DRP_19_ShortfallReason(t *testing.T) {
	cases := []struct {
		name  string
		lines []Receipt
		total int
		want  string
	}{
		{"EC-82 kemasan rusak", []Receipt{{Declared: 20, Received: 17, Condition: "PACKAGING_DAMAGED"}}, 3, ReasonDamagedOnArrival},
		{"EC-81 tidak sampai", []Receipt{{Declared: 20, Received: 0, Condition: ConditionGood}}, 20, ReasonNotDelivered},
		{"EC-08 kurang tanpa rusak", []Receipt{{Declared: 20, Received: 18, Condition: ConditionGood}}, 2, ReasonQtyMismatch},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			shortfall := ShortfallOf(tc.lines)
			if shortfall.Total != tc.total || shortfall.Reason() != tc.want {
				t.Fatalf("shortfall = %+v reason %s", shortfall, shortfall.Reason())
			}
		})
	}
}

func TestBR_DRP_ValidationRules(t *testing.T) {
	dropDate := localAt(10, 0, 0)
	before := localAt(9, 0, 0)
	fields := ValidateLines([]Line{{ProductKey: "a", Qty: 0}, {ProductKey: "b", Qty: 3, ExpiresOn: &before}}, dropDate)
	codes := []string{}
	for _, field := range fields {
		codes = append(codes, field.Code)
	}
	if !slices.Contains(codes, "QTY_RANGE") || !slices.Contains(codes, "EXPIRY_BEFORE_DROP") {
		t.Fatalf("BR-DRP-02 and BR-DRP-05 codes = %v", codes)
	}
	if len(ValidateRejection(Rejection{Reason: ReasonQtyMismatch, Note: "terlalu pendek"})) == 0 {
		t.Fatal("BR-DRP-09 note shorter than 20 characters must fail")
	}
	receipt := []Receipt{{Declared: 5, Received: 4, Condition: "WET"}}
	if !slices.ContainsFunc(ValidateReceipt(receipt), func(f kernel.FieldError) bool { return f.Code == "CONDITION_PHOTO_REQUIRED" }) {
		t.Fatal("BR-DRP-19 damaged condition needs a photo")
	}
	if CanStoreCancel(localAt(1, 8, 0), localAt(1, 8, 16), false) {
		t.Fatal("FR-DRP-12 store cancel window is 15 minutes")
	}
	shelfLife := 2
	if got := DefaultExpiry(dropDate, &shelfLife); !got.Equal(localAt(12, 0, 0)) {
		t.Fatalf("BR-PRD-02 default expiry = %v", got)
	}
}
