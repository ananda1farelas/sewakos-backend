package repository

import (
	"context"
	"github.com/ananda1farelas/sewakos-backend/app/model"
)

// RentalLogRepository menyediakan akses database untuk riwayat penyewaan.
type RentalLogRepository interface {
	WithTx(tx DBTX) RentalLogRepository
	Insert(ctx context.Context, log *model.RentalLog) error
	FindByRental(ctx context.Context, rentalID int) ([]model.RentalLog, error)
}

type rentalLogRepository struct {
	db DBTX
}

// NewRentalLogRepository membuat repository riwayat penyewaan baru.
func NewRentalLogRepository(db DBTX) RentalLogRepository {
	return &rentalLogRepository{db: db}
}

// WithTx membuat repository baru yang menggunakan transaksi.
func (r *rentalLogRepository) WithTx(tx DBTX) RentalLogRepository {
	return &rentalLogRepository{db: tx}
}

// Insert menyimpan catatan perubahan status penyewaan.
func (r *rentalLogRepository) Insert(
	ctx context.Context,
	log *model.RentalLog,
) error {
	query := `
		INSERT INTO rental_logs (
			rental_id, actor_id, from_status, to_status, note
		)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at`

	return r.db.QueryRow(
		ctx,
		query,
		log.RentalID,
		log.ActorID,
		log.FromStatus,
		log.ToStatus,
		log.Note,
	).Scan(&log.ID, &log.CreatedAt)
}

// FindByRental mengambil seluruh riwayat berdasarkan ID penyewaan.
func (r *rentalLogRepository) FindByRental(
	ctx context.Context,
	rentalID int,
) ([]model.RentalLog, error) {
	query := `
		SELECT
			id, rental_id, actor_id, from_status,
			to_status, COALESCE(note, ''), created_at
		FROM rental_logs
		WHERE rental_id = $1
		ORDER BY created_at ASC, id ASC`

	rows, err := r.db.Query(ctx, query, rentalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	logs := make([]model.RentalLog, 0)

	for rows.Next() {
		var log model.RentalLog

		err := rows.Scan(
			&log.ID,
			&log.RentalID,
			&log.ActorID,
			&log.FromStatus,
			&log.ToStatus,
			&log.Note,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		logs = append(logs, log)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return logs, nil
}
