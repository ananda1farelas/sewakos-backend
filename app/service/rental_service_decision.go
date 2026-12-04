package service

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

// Approve menyetujui pengajuan penyewaan kamar.
func (s *RentalService) Approve(
	ctx context.Context,
	ownerID int,
	rentalID int,
) (*model.Rental, error) {
	var approvedRental *model.Rental

	err := s.roomRepo.WithTx(ctx, func(tx repository.DBTX) error {
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		// Ambil data awal untuk mengetahui kamar yang akan diproses.
		rentalInfo, err := txRentalRepo.FindByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Kunci kamar terlebih dahulu agar urutan locking konsisten.
		room, err := s.roomRepo.LockByID(ctx, tx, rentalInfo.RoomID)
		if err != nil {
			return err
		}

		// Setelah kamar terkunci, kunci rental yang akan diproses.
		rental, err := txRentalRepo.LockByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Pastikan kamar dimiliki oleh owner yang melakukan keputusan.
		if room.OwnerID != ownerID {
			return helper.ErrForbidden("kamu tidak memiliki akses ke kamar ini")
		}

		// Pastikan status rental masih pending.
		if !CanTransition(rental.Status, "approved") {
			return helper.ErrValidation(map[string]string{
				"status": "pengajuan penyewaan tidak dapat disetujui",
			})
		}

		if !room.IsActive {
			return helper.ErrValidation(map[string]string{
				"room_id": "kamar sedang tidak aktif",
			})
		}

		// Periksa bentrokan dengan penyewaan yang sudah disetujui.
		hasOverlap, err := txRentalRepo.HasOverlap(
			ctx,
			rental.RoomID,
			rental.StartDate,
			rental.EndDate,
		)
		if err != nil {
			return err
		}

		if hasOverlap {
			return helper.ErrValidation(map[string]string{
				"rental": "periode penyewaan bertumpang tindih dengan penyewaan lain",
			})
		}

		// Tolak pengajuan pending lain yang periodenya bertumpang tindih.
		overlappingRentals, err := txRentalRepo.ListPendingOverlapping(
			ctx,
			rental.RoomID,
			rental.StartDate,
			rental.EndDate,
		)
		if err != nil {
			return err
		}

		for _, overlapping := range overlappingRentals {
			if overlapping.ID == rental.ID {
				continue
			}

			if !CanTransition(overlapping.Status, "rejected") {
				continue
			}

			if err := txRentalRepo.UpdateStatus(
				ctx,
				overlapping.ID,
				"rejected",
			); err != nil {
				return err
			}

			previousStatus := overlapping.Status

			if err := txLogRepo.Insert(ctx, &model.RentalLog{
				RentalID:   overlapping.ID,
				ActorID:    ownerID,
				FromStatus: &previousStatus,
				ToStatus:   "rejected",
				Note:       "Pengajuan ditolak karena periode bertumpang tindih",
			}); err != nil {
				return err
			}

			payload, err := json.Marshal(map[string]any{
				"user_id": overlapping.TenantID,
				"channel": "email",
				"subject": "Pengajuan penyewaan ditolak",
				"body":    "Pengajuan penyewaan kamar kamu ditolak karena periode bertumpang tindih.",
			})
			if err != nil {
				return err
			}

			if _, err := txOutboxRepo.Insert(ctx, &model.Outbox{
				EventType: "rental.rejected",
				Payload:   payload,
			}); err != nil {
				return err
			}
		}

		// Setujui pengajuan utama.
		if err := txRentalRepo.UpdateStatus(
			ctx,
			rental.ID,
			"approved",
		); err != nil {
			return err
		}

		previousStatus := rental.Status
		if err := txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID:   rental.ID,
			ActorID:    ownerID,
			FromStatus: &previousStatus,
			ToStatus:   "approved",
			Note:       "Pengajuan penyewaan disetujui",
		}); err != nil {
			return err
		}

		// Simpan event notifikasi dalam transaksi yang sama.
		payload, err := json.Marshal(map[string]any{
			"user_id": rental.TenantID,
			"channel": "email",
			"subject": "Pengajuan penyewaan disetujui",
			"body":    "Pengajuan penyewaan kamar kamu telah disetujui.",
		})
		if err != nil {
			return err
		}

		if _, err := txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.approved",
			Payload:   payload,
		}); err != nil {
			return err
		}

		rental.Status = "approved"
		approvedRental = rental

		return nil
	})

	if err != nil {
		return nil, err
	}

	return approvedRental, nil
}

// Reject menolak pengajuan penyewaan kamar.
func (s *RentalService) Reject(
	ctx context.Context,
	ownerID int,
	rentalID int,
	req RentalRejectRequest,
) (*model.Rental, error) {
	var rejectedRental *model.Rental

	err := s.roomRepo.WithTx(ctx, func(tx repository.DBTX) error {
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		// Validasi alasan penolakan.
		if strings.TrimSpace(req.Reason) == "" {
			return helper.ErrValidation(map[string]string{
				"reason": "alasan penolakan wajib diisi",
			})
		}

		// Ambil data awal untuk mengetahui kamar.
		rentalInfo, err := txRentalRepo.FindByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Kunci kamar terlebih dahulu.
		room, err := s.roomRepo.LockByID(ctx, tx, rentalInfo.RoomID)
		if err != nil {
			return err
		}

		// Setelah kamar terkunci, kunci rental.
		rental, err := txRentalRepo.LockByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Pastikan owner memiliki kamar tersebut.
		if room.OwnerID != ownerID {
			return helper.ErrForbidden("kamu tidak memiliki akses ke kamar ini")
		}

		// Pastikan rental masih bisa ditolak.
		if !CanTransition(rental.Status, "rejected") {
			return helper.ErrValidation(map[string]string{
				"status": "pengajuan penyewaan tidak dapat ditolak",
			})
		}

		previousStatus := rental.Status
		reason := strings.TrimSpace(req.Reason)

		// Ubah status menjadi rejected.
		if err := txRentalRepo.UpdateStatus(
			ctx,
			rental.ID,
			"rejected",
		); err != nil {
			return err
		}

		// Catat riwayat penolakan.
		if err := txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID:   rental.ID,
			ActorID:    ownerID,
			FromStatus: &previousStatus,
			ToStatus:   "rejected",
			Note:       reason,
		}); err != nil {
			return err
		}

		// Siapkan notifikasi penolakan.
		payload, err := json.Marshal(map[string]any{
			"user_id": rental.TenantID,
			"channel": "email",
			"subject": "Pengajuan penyewaan ditolak",
			"body":    "Pengajuan penyewaan kamar kamu ditolak. Alasan: " + reason,
		})
		if err != nil {
			return err
		}

		// Simpan event outbox dalam transaksi yang sama.
		if _, err := txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.rejected",
			Payload:   payload,
		}); err != nil {
			return err
		}

		rental.Status = "rejected"
		rejectedRental = rental

		return nil
	})

	if err != nil {
		return nil, err
	}

	return rejectedRental, nil
}

// End mengakhiri penyewaan kamar yang sudah disetujui.
func (s *RentalService) End(
	ctx context.Context,
	ownerID int,
	rentalID int,
) (*model.Rental, error) {
	var endedRental *model.Rental

	err := s.roomRepo.WithTx(ctx, func(tx repository.DBTX) error {
		txRentalRepo := s.rentalRepo.WithTx(tx)
		txLogRepo := s.rentalLogRepo.WithTx(tx)
		txOutboxRepo := s.outboxRepo.WithTx(tx)

		// Ambil data awal untuk mengetahui kamar.
		rentalInfo, err := txRentalRepo.FindByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Kunci kamar terlebih dahulu agar urutan locking konsisten.
		room, err := s.roomRepo.LockByID(ctx, tx, rentalInfo.RoomID)
		if err != nil {
			return err
		}

		// Setelah kamar terkunci, kunci rental.
		rental, err := txRentalRepo.LockByID(ctx, rentalID)
		if err != nil {
			return err
		}

		// Pastikan kamar dimiliki oleh owner yang melakukan tindakan.
		if room.OwnerID != ownerID {
			return helper.ErrForbidden("kamu tidak memiliki akses ke kamar ini")
		}

		// Pastikan rental dapat diakhiri.
		if !CanTransition(rental.Status, "ended") {
			return helper.ErrValidation(map[string]string{
				"status": "penyewaan tidak dapat diakhiri",
			})
		}

		previousStatus := rental.Status

		// Ubah status rental menjadi ended.
		if err := txRentalRepo.UpdateStatus(
			ctx,
			rental.ID,
			"ended",
		); err != nil {
			return err
		}

		// Catat riwayat perubahan status.
		if err := txLogRepo.Insert(ctx, &model.RentalLog{
			RentalID:   rental.ID,
			ActorID:    ownerID,
			FromStatus: &previousStatus,
			ToStatus:   "ended",
			Note:       "Penyewaan telah diakhiri",
		}); err != nil {
			return err
		}

		// Siapkan notifikasi kepada penyewa.
		payload, err := json.Marshal(map[string]any{
			"user_id": rental.TenantID,
			"channel": "email",
			"subject": "Penyewaan telah diakhiri",
			"body":    "Penyewaan kamar kos kamu telah diakhiri.",
		})
		if err != nil {
			return err
		}

		// Simpan event outbox dalam transaksi yang sama.
		if _, err := txOutboxRepo.Insert(ctx, &model.Outbox{
			EventType: "rental.ended",
			Payload:   payload,
		}); err != nil {
			return err
		}

		rental.Status = "ended"
		endedRental = rental

		return nil
	})

	if err != nil {
		return nil, err
	}

	return endedRental, nil
}
