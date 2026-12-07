package service

import (
	"testing"
	"time"
)

func TestValidatePeriod(t *testing.T) {
	today := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name           string
		startDate      time.Time
		durationMonths int
		wantError      bool
	}{
		{
			name:           "valid period",
			startDate:      today,
			durationMonths: 1,
			wantError:      false,
		},
		{
			name:           "same date with different time",
			startDate:      today.Add(12 * time.Hour),
			durationMonths: 1,
			wantError:      false,
		},
		{
			name:           "start date in the past",
			startDate:      today.AddDate(0, 0, -1),
			durationMonths: 1,
			wantError:      true,
		},
		{
			name:           "duration is zero",
			startDate:      today,
			durationMonths: 0,
			wantError:      true,
		},
		{
			name:           "duration is negative",
			startDate:      today,
			durationMonths: -1,
			wantError:      true,
		},
		{
			name:           "past date and invalid duration",
			startDate:      today.AddDate(0, 0, -1),
			durationMonths: 0,
			wantError:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePeriod(tt.startDate, today, tt.durationMonths)

			if (err != nil) != tt.wantError {
				t.Fatalf("ValidatePeriod() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

func TestCalcEndDate(t *testing.T) {
	start := time.Date(2026, 12, 5, 10, 30, 0, 0, time.UTC)
	want := time.Date(2027, 3, 5, 10, 30, 0, 0, time.UTC)

	got := CalcEndDate(start, 3)

	if !got.Equal(want) {
		t.Fatalf("CalcEndDate() = %v, want %v", got, want)
	}
}

func TestCalcTotalPrice(t *testing.T) {
	tests := []struct {
		name          string
		pricePerMonth int64
		duration      int
		want          int64
	}{
		{
			name:          "normal calculation",
			pricePerMonth: 1000000,
			duration:      3,
			want:          3000000,
		},
		{
			name:          "one month",
			pricePerMonth: 500000,
			duration:      1,
			want:          500000,
		},
		{
			name:          "zero duration",
			pricePerMonth: 500000,
			duration:      0,
			want:          0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalcTotalPrice(tt.pricePerMonth, tt.duration)

			if got != tt.want {
				t.Fatalf("CalcTotalPrice() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestIsOverlap(t *testing.T) {
	base := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	tests := []struct {
		name   string
		startA time.Time
		endA   time.Time
		startB time.Time
		endB   time.Time
		want   bool
	}{
		{
			name:   "overlapping periods",
			startA: base,
			endA:   base.AddDate(0, 1, 0),
			startB: base.AddDate(0, 0, 15),
			endB:   base.AddDate(0, 2, 0),
			want:   true,
		},
		{
			name:   "adjacent periods",
			startA: base,
			endA:   base.AddDate(0, 1, 0),
			startB: base.AddDate(0, 1, 0),
			endB:   base.AddDate(0, 2, 0),
			want:   false,
		},
		{
			name:   "separate periods",
			startA: base,
			endA:   base.AddDate(0, 1, 0),
			startB: base.AddDate(0, 2, 0),
			endB:   base.AddDate(0, 3, 0),
			want:   false,
		},
		{
			name:   "contained period",
			startA: base,
			endA:   base.AddDate(0, 3, 0),
			startB: base.AddDate(0, 1, 0),
			endB:   base.AddDate(0, 2, 0),
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsOverlap(tt.startA, tt.endA, tt.startB, tt.endB)

			if got != tt.want {
				t.Fatalf("IsOverlap() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCanTransition(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want bool
	}{
		{"pending to approved", "pending", "approved", true},
		{"pending to rejected", "pending", "rejected", true},
		{"pending to cancelled", "pending", "cancelled", true},
		{"approved to cancelled", "approved", "cancelled", true},
		{"approved to ended", "approved", "ended", true},
		{"pending to ended", "pending", "ended", false},
		{"approved to rejected", "approved", "rejected", false},
		{"rejected to approved", "rejected", "approved", false},
		{"cancelled to ended", "cancelled", "ended", false},
		{"ended to cancelled", "ended", "cancelled", false},
		{"unknown status", "unknown", "approved", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CanTransition(tt.from, tt.to)

			if got != tt.want {
				t.Fatalf("CanTransition(%q, %q) = %v, want %v",
					tt.from, tt.to, got, tt.want)
			}
		})
	}
}

func TestWithinActiveLimit(t *testing.T) {
	tests := []struct {
		count int
		want  bool
	}{
		{count: -1, want: false},
		{count: 0, want: true},
		{count: 1, want: true},
		{count: 2, want: false},
		{count: 3, want: false},
	}

	for _, tt := range tests {
		t.Run(time.Duration(tt.count).String(), func(t *testing.T) {
			got := WithinActiveLimit(tt.count)

			if got != tt.want {
				t.Fatalf("WithinActiveLimit(%d) = %v, want %v",
					tt.count, got, tt.want)
			}
		})
	}
}
