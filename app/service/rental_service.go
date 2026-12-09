package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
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

// Cancel membatalkan penyewaan milik tenant sebelum tanggal mulai.
func (s *RentalService) Cancel(
	ctx context.Context,
	tenantID int,
	rentalID int,
) error {
	return s.roomRepo.WithTx(ctx, func(tx repository.DBTX) error {
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		rental, err := txRentalRepo.LockByID(ctx, rentalID)
		if err != nil {
			return err
		}

		if rental.TenantID != tenantID {
			return helper.ErrForbidden("penyewaan bukan milik Anda")
		}

		if !CanTransition(rental.Status, "cancelled") {
			return helper.ErrConflict("status penyewaan tidak dapat dibatalkan")
		}

		now := time.Now()
		startDate := rental.StartDate.In(now.Location())

		todayDate := time.Date(
			now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location(),
		)
		rentalStartDate := time.Date(
			startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location(),
		)

		if !todayDate.Before(rentalStartDate) {
			return helper.ErrConflict("penyewaan tidak dapat dibatalkan setelah tanggal mulai")
		}

		if err := txRentalRepo.UpdateStatus(ctx, rentalID, "cancelled"); err != nil {
			return err
		}

		fromStatus := rental.Status
		if err := txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID:   rentalID,
			ActorID:    tenantID,
			FromStatus: &fromStatus,
			ToStatus:   "cancelled",
			Note:       "Penyewaan dibatalkan oleh penyewa",
		}); err != nil {
			return err
		}

		payload, err := json.Marshal(map[string]any{
			"user_id": rental.TenantID,
			"channel": "email",
			"subject": "Penyewaan dibatalkan",
			"body":    "Penyewaan kamar telah dibatalkan.",
		})
		if err != nil {
			return err
		}

		_, err = txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.cancelled",
			Payload:   payload,
		})
		return err
	})
}

// Mine mengambil daftar penyewaan milik tenant.
func (s *RentalService) Mine(
	ctx context.Context,
	tenantID int,
	query model.RentalListQuery,
) ([]model.Rental, int, error) {
	return s.rentalRepo.FindByTenant(ctx, tenantID, query)
}

// Incoming mengambil daftar penyewaan kamar milik owner.
func (s *RentalService) Incoming(
	ctx context.Context,
	ownerID int,
	query model.RentalListQuery,
) ([]model.Rental, int, error) {
	return s.rentalRepo.FindByOwner(ctx, ownerID, query)
}

// Get mengambil detail penyewaan dengan pemeriksaan hak akses.
func (s *RentalService) Get(
	ctx context.Context,
	userID int,
	role string,
	rentalID int,
) (*model.Rental, error) {
	rental, err := s.rentalRepo.FindByID(ctx, rentalID)
	if err != nil {
		return nil, err
	}

	switch role {
	case "tenant":
		if rental.TenantID != userID {
			return nil, helper.ErrForbidden("penyewaan bukan milik Anda")
		}

	case "owner":
		room, err := s.roomRepo.FindByID(ctx, rental.RoomID)
		if err != nil {
			return nil, err
		}

		if room.OwnerID != userID {
			return nil, helper.ErrForbidden("kamar bukan milik Anda")
		}

	default:
		return nil, helper.ErrForbidden("role tidak memiliki akses")
	}

	return rental, nil
}
