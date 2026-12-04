package service

import (
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/repository"
)

// RentalService menangani proses bisnis penyewaan kamar.
type RentalService struct {
	roomRepo      repository.RoomRepository
	rentalRepo    repository.RentalRepository
	rentalLogRepo repository.RentalLogRepository
	outboxRepo    repository.OutboxRepository
}

// NewRentalService membuat service penyewaan baru.
func NewRentalService(
	roomRepo repository.RoomRepository,
	rentalRepo repository.RentalRepository,
	rentalLogRepo repository.RentalLogRepository,
	outboxRepo repository.OutboxRepository,
) *RentalService {
	return &RentalService{
		roomRepo:      roomRepo,
		rentalRepo:    rentalRepo,
		rentalLogRepo: rentalLogRepo,
		outboxRepo:    outboxRepo,
	}
}

// RentalSubmitRequest berisi data pengajuan penyewaan.
type RentalSubmitRequest struct {
	RoomID         int       `json:"room_id"`
	StartDate      time.Time `json:"start_date"`
	DurationMonths int       `json:"duration_months"`
	Note           string    `json:"note"`
}

// RentalRejectRequest berisi alasan penolakan penyewaan.
type RentalRejectRequest struct {
	Reason string `json:"reason"`
}
