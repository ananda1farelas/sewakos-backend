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
