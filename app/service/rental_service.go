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

// Submit membuat pengajuan penyewaan baru.
func (s *RentalService) Submit(
	ctx context.Context,
	tenantID int,
	req RentalSubmitRequest,
) (*model.Rental, error) {
	var createdRental *model.Rental

	err := s.roomRepo.WithTx(ctx, func(tx repository.DBTX) error {
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		room, err := s.roomRepo.LockByID(ctx, tx, req.RoomID)
		if err != nil {
			return err
		}

		if !room.IsActive {
			return helper.ErrValidation(map[string]string{
				"room_id": "kamar sedang tidak aktif",
			})
		}

		today := time.Now()
		if appErr := ValidatePeriod(
			req.StartDate,
			today,
			req.DurationMonths,
		); appErr != nil {
			return appErr
		}

		if err := txRentalRepo.LockTenant(ctx, tenantID); err != nil {
			return err
		}

		activeCount, err := txRentalRepo.CountActiveByTenant(ctx, tenantID)
		if err != nil {
			return err
		}

		if !WithinActiveLimit(activeCount) {
			return helper.ErrValidation(map[string]string{
				"rental": "maksimal memiliki 2 penyewaan aktif",
			})
		}

		endDate := CalcEndDate(req.StartDate, req.DurationMonths)

		hasOverlap, err := txRentalRepo.HasOverlap(
			ctx,
			req.RoomID,
			req.StartDate,
			endDate,
		)
		if err != nil {
			return err
		}

		if hasOverlap {
			return helper.ErrValidation(map[string]string{
				"start_date": "periode penyewaan bertumpang tindih",
			})
		}

		totalPrice := CalcTotalPrice(
			room.PricePerMonth,
			req.DurationMonths,
		)

		rental := &model.Rental{
			TenantID:       tenantID,
			RoomID:         room.ID,
			StartDate:      req.StartDate,
			DurationMonths: req.DurationMonths,
			EndDate:        endDate,
			TotalPrice:     int(totalPrice),
			Status:         "pending",
			Note:           req.Note,
		}

		createdRental, err = txRentalRepo.Create(ctx, rental)
		if err != nil {
			return err
		}

		if err := txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID: createdRental.ID,
			ActorID:  tenantID,
			ToStatus: "pending",
			Note:     "Pengajuan penyewaan dibuat",
		}); err != nil {
			return err
		}

		payload, err := json.Marshal(map[string]any{
			"user_id": tenantID,
			"channel": "email",
			"subject": "Status penyewaan kamar",
			"body":    "Pengajuan penyewaan berhasil.",
		})
		if err != nil {
			return err
		}

		_, err = txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.submitted",
			Payload:   payload,
		})
		return err
	})

	if err != nil {
		return nil, err
	}

	return createdRental, nil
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

		todayDate := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		rentalStartDate := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())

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
) ([]model.Rental, error) {
	return s.rentalRepo.FindByTenant(ctx, tenantID)
}

// Incoming mengambil daftar penyewaan untuk kamar milik owner.
func (s *RentalService) Incoming(
	ctx context.Context,
	ownerID int,
) ([]model.Rental, error) {
	return s.rentalRepo.FindByOwner(ctx, ownerID)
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
