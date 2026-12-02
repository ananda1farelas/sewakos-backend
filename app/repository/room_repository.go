package repository

import (
	"context"
	"errors"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository interface {
	WithTx(context.Context, func(DBTX) error) error
	Create(context.Context, *model.Room) (*model.Room, error)
	FindByID(context.Context, int) (*model.Room, error)
	Update(context.Context, *model.Room) error
	Delete(context.Context, int) error
	LockByID(context.Context, DBTX, int) (*model.Room, error)
	HasActiveRentals(context.Context, int) (bool, error)
}

type roomRepository struct {
	db *pgxpool.Pool
	tx *TxManager
}

func NewRoomRepository(db *pgxpool.Pool, tx *TxManager) RoomRepository {
	return &roomRepository{db: db, tx: tx}
}
func (r *roomRepository) WithTx(ctx context.Context, fn func(DBTX) error) error {
	return r.tx.WithTx(ctx, fn)
}

const roomColumns = `id, owner_id, code, name, address, gender_type, price_per_month, facilities, is_active, version, created_at`

type rowScanner interface{ Scan(...any) error }

func scanRoom(row rowScanner) (*model.Room, error) {
	var v model.Room
	err := row.Scan(&v.ID, &v.OwnerID, &v.Code, &v.Name, &v.Address, &v.GenderType, &v.PricePerMonth, &v.Facilities, &v.IsActive, &v.Version, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}
func (r *roomRepository) Create(ctx context.Context, v *model.Room) (*model.Room, error) {
	q := `INSERT INTO kos_rooms(owner_id,code,name,address,gender_type,price_per_month,facilities,is_active) VALUES($1,$2,$3,$4,$5,$6,$7,TRUE) RETURNING ` + roomColumns
	out, e := scanRoom(r.db.QueryRow(ctx, q, v.OwnerID, v.Code, v.Name, v.Address, v.GenderType, v.PricePerMonth, v.Facilities))
	if isUniqueViolation(e) {
		return nil, ErrDuplicate
	}
	return out, e
}
func (r *roomRepository) FindByID(ctx context.Context, id int) (*model.Room, error) {
	return scanRoom(r.db.QueryRow(ctx, `SELECT `+roomColumns+` FROM kos_rooms WHERE id=$1`, id))
}
func (r *roomRepository) Update(ctx context.Context, v *model.Room) error {
	tag, e := r.db.Exec(ctx, `UPDATE kos_rooms SET name=$1,address=$2,gender_type=$3,price_per_month=$4,facilities=$5,is_active=$6,version=version+1 WHERE id=$7 AND owner_id=$8 AND version=$9`, v.Name, v.Address, v.GenderType, v.PricePerMonth, v.Facilities, v.IsActive, v.ID, v.OwnerID, v.Version)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return ErrVersionConflict
	}
	return nil
}
func (r *roomRepository) Delete(ctx context.Context, id int) error {
	tag, e := r.db.Exec(ctx, `DELETE FROM kos_rooms WHERE id=$1`, id)
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
func (r *roomRepository) LockByID(ctx context.Context, tx DBTX, id int) (*model.Room, error) {
	return scanRoom(tx.QueryRow(ctx, `SELECT `+roomColumns+` FROM kos_rooms WHERE id=$1 FOR UPDATE`, id))
}
func (r *roomRepository) HasActiveRentals(ctx context.Context, id int) (bool, error) {
	var exists bool
	e := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rentals WHERE room_id=$1 AND status IN ('pending','approved'))`, id).Scan(&exists)
	return exists, e
}