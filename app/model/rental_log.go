package model

import "time"

// RentalLog mencatat setiap perubahan status penyewaan.
type RentalLog struct {
	ID         int       `json:"id"`
	RentalID   int       `json:"rental_id"`
	ActorID    int       `json:"actor_id"`
	FromStatus *string   `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	Note       string    `json:"note,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
