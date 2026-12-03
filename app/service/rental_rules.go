package service

import (
	"time"

	"github.com/ananda1farelas/sewakos-backend/helper"
)

// ValidatePeriod memastikan tanggal mulai tidak di masa lalu
// dan durasi penyewaan minimal satu bulan.
func ValidatePeriod(startDate, today time.Time, durationMonths int) *helper.AppError {
	errs := map[string]string{}

	if durationMonths < 1 {
		errs["duration_months"] = "durasi penyewaan minimal 1 bulan"
	}

	start := dateOnly(startDate)
	current := dateOnly(today)

	if start.Before(current) {
		errs["start_date"] = "tanggal mulai tidak boleh di masa lalu"
	}

	if len(errs) > 0 {
		return helper.ErrValidation(errs)
	}

	return nil
}

// dateOnly mengambil bagian tanggal tanpa jam.
func dateOnly(date time.Time) time.Time {
	return time.Date(
		date.Year(),
		date.Month(),
		date.Day(),
		0, 0, 0, 0,
		time.UTC,
	)
}

// CalcEndDate menghitung tanggal berakhir berdasarkan durasi bulan.
func CalcEndDate(startDate time.Time, durationMonths int) time.Time {
	return startDate.AddDate(0, durationMonths, 0)
}

// CalcTotalPrice menghitung total harga berdasarkan harga bulanan.
func CalcTotalPrice(pricePerMonth int64, durationMonths int) int64 {
	return pricePerMonth * int64(durationMonths)
}

// IsOverlap memeriksa apakah dua periode penyewaan saling tumpang tindih.
func IsOverlap(startA, endA, startB, endB time.Time) bool {
	return startA.Before(endB) && endA.After(startB)
}

// CanTransition memeriksa apakah perubahan status penyewaan diperbolehkan.
func CanTransition(from, to string) bool {
	switch from {
	case "pending":
		return to == "approved" ||
			to == "rejected" ||
			to == "cancelled"

	case "approved":
		return to == "cancelled" ||
			to == "ended"

	default:
		return false
	}
}

// WithinActiveLimit memastikan penyewa belum memiliki 2 penyewaan aktif.
func WithinActiveLimit(activeCount int) bool {
	return activeCount >= 0 && activeCount < 2
}
