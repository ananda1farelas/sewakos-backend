package model

import "time"

type Review struct {
	ID        string    `bson:"_id,omitempty" json:"id,omitempty"`
	RoomID    int       `bson:"room_id" json:"room_id"`
	TenantID  int       `bson:"tenant_id" json:"tenant_id"`
	Rating    int       `bson:"rating" json:"rating"`
	Comment   string    `bson:"comment" json:"comment"`
	Reply     string    `bson:"reply,omitempty" json:"reply,omitempty"`
	HelpfulBy []int     `bson:"helpful_by,omitempty" json:"helpful_by,omitempty"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type ReviewCreateRequest struct {
	Rating  int    `json:"rating" validate:"required,gte=1,lte=5"`
	Comment string `json:"comment" validate:"required,min=3,max=2000"`
}

type ReviewReplyRequest struct {
	Reply string `json:"reply" validate:"required,min=1,max=2000"`
}
type ReviewSummary struct {
	Average float64 `bson:"average" json:"average"`
	Count   int64   `bson:"count" json:"count"`
}