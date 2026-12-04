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
		// Gunakan repository yang terhubung ke transaksi yang sama.
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		// Kunci kamar agar tidak diproses bersamaan oleh transaksi lain.
		room, err := s.roomRepo.LockByID(ctx, tx, req.RoomID)
		if err != nil {
			return err
		}

		if !room.IsActive {
			return helper.ErrValidation(map[string]string{
				"room_id": "kamar sedang tidak aktif",
			})
		}

		// Validasi tanggal mulai dan durasi penyewaan.
		today := time.Now()
		if appErr := ValidatePeriod(
			req.StartDate,
			today,
			req.DurationMonths,
		); appErr != nil {
			return appErr
		}

		// Kunci tenant agar pengajuan bersamaan diproses bergantian.
		if err := txRentalRepo.LockTenant(ctx, tenantID); err != nil {
			return err
		}

		// Periksa batas maksimal penyewaan aktif tenant.
		activeCount, err := txRentalRepo.CountActiveByTenant(ctx, tenantID)
		if err != nil {
			return err
		}

		if !WithinActiveLimit(activeCount) {
			return helper.ErrValidation(map[string]string{
				"rental": "maksimal memiliki 2 penyewaan aktif",
			})
		}

		// Hitung tanggal berakhir.
		endDate := CalcEndDate(req.StartDate, req.DurationMonths)

		// Periksa bentrokan dengan penyewaan yang sudah disetujui.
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

		// Hitung total harga berdasarkan harga kamar saat pengajuan.
		totalPrice := CalcTotalPrice(
			room.PricePerMonth,
			req.DurationMonths,
		)

		// Buat data penyewaan dengan status pending.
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

		// Catat riwayat pengajuan.
		err = txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID: createdRental.ID,
			ActorID:  tenantID,
			ToStatus: "pending",
			Note:     "Pengajuan penyewaan dibuat",
		})
		if err != nil {
			return err
		}

		// Siapkan payload notifikasi untuk outbox.
		payload, err := json.Marshal(map[string]any{
			"user_id": tenantID,
			"channel": "email",
			"subject": "Status penyewaan kamar",
			"body":    "Pengajuan penyewaan berhasil.",
		})
		if err != nil {
			return err
		}

		// Simpan event outbox dalam transaksi yang sama.
		_, err = txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.submitted",
			Payload:   payload,
		})
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return createdRental, nil
}
