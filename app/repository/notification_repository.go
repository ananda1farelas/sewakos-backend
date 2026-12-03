package repository

import (
	"context"
	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/jackc/pgx/v5"
)

type NotificationRepository interface {
	Claim(ctx context.Context, notification *model.Notification) (bool, error)
	FindByUser(ctx context.Context, userID int) ([]model.Notification, error)
}

type notificationRepository struct {
	db DBTX
}

func NewNotificationRepository(db DBTX) NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) Claim(ctx context.Context, notification *model.Notification) (bool, error) {
	query := `
		INSERT INTO notifications (outbox_id, user_id, channel, subject, body)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (outbox_id) DO NOTHING
		RETURNING id, created_at`

	err := r.db.QueryRow(
		ctx,
		query,
		notification.OutboxID,
		notification.UserID,
		notification.Channel,
		notification.Subject,
		notification.Body,
	).Scan(&notification.ID, &notification.CreatedAt)

	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}

	return true, nil
}

func (r *notificationRepository) FindByUser(ctx context.Context, userID int) ([]model.Notification, error) {
	query := `
		SELECT id, outbox_id, user_id, channel, subject, body, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC, id DESC`

	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []model.Notification

	for rows.Next() {
		var notification model.Notification

		if err := rows.Scan(
			&notification.ID,
			&notification.OutboxID,
			&notification.UserID,
			&notification.Channel,
			&notification.Subject,
			&notification.Body,
			&notification.CreatedAt,
		); err != nil {
			return nil, err
		}

		notifications = append(notifications, notification)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return notifications, nil
}
