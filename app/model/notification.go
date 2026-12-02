package model

import "time"

type Notification struct {
	ID        int       `json:"id"`
	OutboxID  int       `json:"outbox_id"`
	UserID    int       `json:"user_id"`
	Channel   string    `json:"channel"`
	Subject   string    `json:"subject"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}