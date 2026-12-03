package repository

import (
	"context"
	"errors"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RoomRepository interface {
	WithTx(context.Context, func(DBTX) error) error
	Create(context.Context, *model.Room) (*model.Room, error)
	FindByID(context.Context, int) (*model.Room, error)
	FindAll(context.Context, model.RoomListQuery) ([]model.Room, int, error)
	FindCursor(context.Context, model.RoomListQuery) ([]model.Room, string, error)
	Update(context.Context, *model.Room) error
	Delete(context.Context, int) error
	LockByID(context.Context, DBTX, int) (*model.Room, error)
	FindAvailable(context.Context, time.Time, time.Time, model.RoomListQuery) ([]model.Room, error)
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
func (r *roomRepository) FindAll(ctx context.Context, q model.RoomListQuery) ([]model.Room, int, error) {
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 20
	}
	where := ` FROM kos_rooms WHERE ($1='' OR name ILIKE '%'||$1||'%' OR address ILIKE '%'||$1||'%') AND ($2='' OR gender_type=$2) AND ($3=0 OR price_per_month >= $3) AND ($4=0 OR price_per_month <= $4) AND ($5='' OR $5=ANY(facilities))`
	var total int
	if e := r.db.QueryRow(ctx, `SELECT COUNT(*)`+where, q.Search, q.GenderType, q.MinPrice, q.MaxPrice, q.Facility).Scan(&total); e != nil {
		return nil, 0, e
	}
	order := `created_at DESC,id DESC`
	if q.Sort == "price_asc" {
		order = `price_per_month ASC,id ASC`
	} else if q.Sort == "price_desc" {
		order = `price_per_month DESC,id DESC`
	}
	rows, e := r.db.Query(ctx, `SELECT `+roomColumns+where+` ORDER BY `+order+` LIMIT $6`, q.Search, q.GenderType, q.MinPrice, q.MaxPrice, q.Facility, q.Limit)
	if e != nil {
		return nil, 0, e
	}
	defer rows.Close()
	out := []model.Room{}
	for rows.Next() {
		v, err := scanRoom(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *v)
	}
	return out, total, rows.Err()
}
func (r *roomRepository) FindCursor(ctx context.Context, q model.RoomListQuery) ([]model.Room, string, error) {
	if q.Limit < 1 || q.Limit > 100 {
		q.Limit = 20
	}
	cursor, err := decodeRoomCursor(q.Cursor)
	if err != nil {
		return nil, "", err
	}
	var rows pgx.Rows
	if cursor == nil {
		rows, err = r.db.Query(ctx, `SELECT `+roomColumns+` FROM kos_rooms WHERE is_active=TRUE AND ($1='' OR name ILIKE '%'||$1||'%') ORDER BY created_at DESC,id DESC LIMIT $2`, q.Search, q.Limit+1)
	} else {
		rows, err = r.db.Query(ctx, `SELECT `+roomColumns+` FROM kos_rooms WHERE is_active=TRUE AND ($1='' OR name ILIKE '%'||$1||'%') AND (created_at,id)<($2,$3) ORDER BY created_at DESC,id DESC LIMIT $4`, q.Search, cursor.CreatedAt, cursor.ID, q.Limit+1)
	}
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()
	out := []model.Room{}
	for rows.Next() {
		v, e := scanRoom(rows)
		if e != nil {
			return nil, "", e
		}
		out = append(out, *v)
	}
	if e := rows.Err(); e != nil {
		return nil, "", e
	}
	next := ""
	if len(out) > q.Limit {
		out = out[:q.Limit]
		last := out[len(out)-1]
		next = encodeRoomCursor(last.CreatedAt, last.ID)
	}
	return out, next, nil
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
func (r *roomRepository) FindAvailable(ctx context.Context, start, end time.Time, q model.RoomListQuery) ([]model.Room, error) {
	rows, e := r.db.Query(ctx, `SELECT `+roomColumns+` FROM kos_rooms kr WHERE kr.is_active=TRUE AND NOT EXISTS (SELECT 1 FROM rentals r WHERE r.room_id=kr.id AND r.status IN ('pending','approved') AND r.start_date < $2 AND r.end_date > $1) ORDER BY kr.created_at DESC,kr.id DESC`, start, end)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	out := []model.Room{}
	for rows.Next() {
		v, e := scanRoom(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, *v)
	}
	return out, rows.Err()
}
func (r *roomRepository) HasActiveRentals(ctx context.Context, id int) (bool, error) {
	var exists bool
	e := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM rentals WHERE room_id=$1 AND status IN ('pending','approved'))`, id).Scan(&exists)
	return exists, e
}