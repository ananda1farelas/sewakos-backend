package repository

import (
	"context"
	"errors"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/jackc/pgx/v5"
)

// RentalRepository menyediakan akses database untuk data penyewaan.
type RentalRepository interface {
	WithTx(tx DBTX) RentalRepository
	Create(ctx context.Context, rental *model.Rental) (*model.Rental, error)
	FindByID(ctx context.Context, id int) (*model.Rental, error)
	FindByTenant(ctx context.Context, tenantID int) ([]model.Rental, error)
	FindByOwner(ctx context.Context, ownerID int) ([]model.Rental, error)
	UpdateStatus(ctx context.Context, id int, status string) error
}

type rentalRepository struct {
	db DBTX
}

// NewRentalRepository membuat repository penyewaan baru.
func NewRentalRepository(db DBTX) RentalRepository {
	return &rentalRepository{db: db}
}

// WithTx membuat repository baru yang menggunakan transaksi.
func (r *rentalRepository) WithTx(tx DBTX) RentalRepository {
	return &rentalRepository{db: tx}
}

// rentalColumns berisi daftar kolom yang diambil dari tabel rentals.
const rentalColumns = `
	id, tenant_id, room_id, start_date, duration_months,
	end_date, total_price, status, COALESCE(note, ''), created_at
`

// scanRental membaca satu baris hasil query menjadi model Rental.
func scanRental(row pgx.Row) (*model.Rental, error) {
	var rental model.Rental

	err := row.Scan(
		&rental.ID,
		&rental.TenantID,
		&rental.RoomID,
		&rental.StartDate,
		&rental.DurationMonths,
		&rental.EndDate,
		&rental.TotalPrice,
		&rental.Status,
		&rental.Note,
		&rental.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &rental, nil
}

// Create menyimpan pengajuan penyewaan baru.
func (r *rentalRepository) Create(
	ctx context.Context,
	rental *model.Rental,
) (*model.Rental, error) {
	query := `
		INSERT INTO rentals (
			tenant_id, room_id, start_date, duration_months,
			end_date, total_price, status, note
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at`

	err := r.db.QueryRow(
		ctx,
		query,
		rental.TenantID,
		rental.RoomID,
		rental.StartDate,
		rental.DurationMonths,
		rental.EndDate,
		rental.TotalPrice,
		rental.Status,
		rental.Note,
	).Scan(&rental.ID, &rental.CreatedAt)

	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}

	return rental, nil
}

// FindByID mencari penyewaan berdasarkan ID.
func (r *rentalRepository) FindByID(
	ctx context.Context,
	id int,
) (*model.Rental, error) {
	query := `SELECT ` + rentalColumns + `
		FROM rentals
		WHERE id = $1`

	return scanRental(r.db.QueryRow(ctx, query, id))
}

// FindByTenant mengambil seluruh penyewaan milik tenant.
func (r *rentalRepository) FindByTenant(
	ctx context.Context,
	tenantID int,
) ([]model.Rental, error) {
	query := `SELECT ` + rentalColumns + `
		FROM rentals
		WHERE tenant_id = $1
		ORDER BY created_at DESC`

	return r.findMany(ctx, query, tenantID)
}

// FindByOwner mengambil seluruh penyewaan kamar milik owner.
func (r *rentalRepository) FindByOwner(
	ctx context.Context,
	ownerID int,
) ([]model.Rental, error) {
	query := `
		SELECT
			r.id, r.tenant_id, r.room_id, r.start_date,
			r.duration_months, r.end_date, r.total_price,
			r.status, COALESCE(r.note, ''), r.created_at
		FROM rentals AS r
		INNER JOIN kos_rooms AS room ON room.id = r.room_id
		WHERE room.owner_id = $1
		ORDER BY r.created_at DESC`

	return r.findMany(ctx, query, ownerID)
}

// findMany mengambil banyak data penyewaan.
func (r *rentalRepository) findMany(
	ctx context.Context,
	query string,
	args ...any,
) ([]model.Rental, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rentals := make([]model.Rental, 0)

	for rows.Next() {
		rental, err := scanRental(rows)
		if err != nil {
			return nil, err
		}

		rentals = append(rentals, *rental)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rentals, nil
}

// UpdateStatus mengubah status penyewaan.
func (r *rentalRepository) UpdateStatus(
	ctx context.Context,
	id int,
	status string,
) error {
	query := `
		UPDATE rentals
		SET status = $1
		WHERE id = $2`

	cmd, err := r.db.Exec(ctx, query, status, id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}
