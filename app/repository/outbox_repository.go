package repository

import (
	"context"
	"github.com/ananda1farelas/sewakos-backend/app/model"
)

type OutboxRepository interface {
	WithTx(tx DBTX) OutboxRepository
	Insert(ctx context.Context, outbox *model.Outbox) (*model.Outbox, error)
	FetchUnrelayed(ctx context.Context, limit int) ([]model.Outbox, error)
	MarkRelayed(ctx context.Context, id int) error
}

type outboxRepository struct {
	db DBTX
}

func NewOutboxRepository(db DBTX) OutboxRepository {
	return &outboxRepository{db: db}
}

// WithTx membuat repository baru yang menggunakan transaksi.
func (r *outboxRepository) WithTx(tx DBTX) OutboxRepository {
	return &outboxRepository{db: tx}
}

func (r *outboxRepository) Insert(ctx context.Context, outbox *model.Outbox) (*model.Outbox, error) {
	query := `
		INSERT INTO outbox (event_type, payload)
		VALUES ($1, $2)
		RETURNING id, created_at`

	err := r.db.QueryRow(
		ctx,
		query,
		outbox.EventType,
		outbox.Payload,
	).Scan(&outbox.ID, &outbox.CreatedAt)

	if err != nil {
		return nil, err
	}

	return outbox, nil
}

func (r *outboxRepository) FetchUnrelayed(ctx context.Context, limit int) ([]model.Outbox, error) {
	query := `
		SELECT id, event_type, payload, created_at, relayed_at
		FROM outbox
		WHERE relayed_at IS NULL
		ORDER BY created_at ASC, id ASC
		LIMIT $1`

	rows, err := r.db.Query(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var outboxes []model.Outbox

	for rows.Next() {
		var outbox model.Outbox

		if err := rows.Scan(
			&outbox.ID,
			&outbox.EventType,
			&outbox.Payload,
			&outbox.CreatedAt,
			&outbox.RelayedAt,
		); err != nil {
			return nil, err
		}

		outboxes = append(outboxes, outbox)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return outboxes, nil
}

func (r *outboxRepository) MarkRelayed(ctx context.Context, id int) error {
	query := `
		UPDATE outbox
		SET relayed_at = now()
		WHERE id = $1 AND relayed_at IS NULL`

	_, err := r.db.Exec(ctx, query, id)
	return err
}
