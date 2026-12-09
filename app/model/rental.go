package model

import "time"

// Rental merepresentasikan data penyewaan kamar kos.
type Rental struct {
	ID             int       `json:"id"`
	TenantID       int       `json:"tenant_id"`
	RoomID         int       `json:"room_id"`
	StartDate      time.Time `json:"start_date"`
	DurationMonths int       `json:"duration_months"`
	EndDate        time.Time `json:"end_date"`
	TotalPrice     int       `json:"total_price"`
	Status         string    `json:"status"`
	Note           string    `json:"note,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

// RentalListQuery menyimpan parameter daftar penyewaan.
type RentalListQuery struct {
	Status string
	Sort   string
	Page   int
	Limit  int
}

// Normalize mengatur nilai default dan batas paginasi.
func (q *RentalListQuery) Normalize() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.Limit < 1 {
		q.Limit = 20
	}
	if q.Limit > 100 {
		q.Limit = 100
	}
	if q.Sort == "" {
		q.Sort = "created_at_desc"
	}
}

// Offset menghitung posisi awal data.
func (q RentalListQuery) Offset() int {
	return (q.Page - 1) * q.Limit
}
