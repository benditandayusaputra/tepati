package kernel

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	thousandsGroup = 3
	minutesPerHour = 60
)

var weekdayNames = [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}

func FormatRupiah(amount int64) string {
	sign := ""
	if amount < 0 {
		sign, amount = "-", -amount
	}
	digits := strconv.FormatInt(amount, 10)
	var grouped strings.Builder
	for i, digit := range digits {
		if i > 0 && (len(digits)-i)%thousandsGroup == 0 {
			grouped.WriteByte('.')
		}
		grouped.WriteRune(digit)
	}
	return sign + "Rp" + grouped.String()
}

func WeekdayName(weekday time.Weekday) string {
	return weekdayNames[weekday]
}

func ClockLabel(minutes int) string {
	return fmt.Sprintf("%02d.%02d", minutes/minutesPerHour, minutes%minutesPerHour)
}

func PercentLabel(bps int) string {
	whole, fraction := bps/100, bps%100
	if fraction == 0 {
		return strconv.Itoa(whole) + "%"
	}
	return strings.TrimRight(fmt.Sprintf("%d,%02d", whole, fraction), "0") + "%"
}
