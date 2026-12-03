package model

import "time"

type Room struct {
	ID            int       `json:"id"`
	OwnerID       int       `json:"owner_id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Address       string    `json:"address"`
	GenderType    string    `json:"gender_type"`
	PricePerMonth int64     `json:"price_per_month"`
	Facilities    []string  `json:"facilities"`
	IsActive      bool      `json:"is_active"`
	Version       int       `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
}

type RoomCreateRequest struct {
	Code          string   `json:"code" validate:"required,roomcode"`
	Name          string   `json:"name" validate:"required,min=2,max=120"`
	Address       string   `json:"address" validate:"required,min=5,max=500"`
	GenderType    string   `json:"gender_type" validate:"required,oneof=putra putri campur"`
	PricePerMonth int64    `json:"price_per_month" validate:"required,gte=1"`
	Facilities    []string `json:"facilities"`
}

type RoomReplaceRequest struct {
	Name          string   `json:"name" validate:"required,min=2,max=120"`
	Address       string   `json:"address" validate:"required,min=5,max=500"`
	GenderType    string   `json:"gender_type" validate:"required,oneof=putra putri campur"`
	PricePerMonth int64    `json:"price_per_month" validate:"required,gte=1"`
	Facilities    []string `json:"facilities"`
	IsActive      bool     `json:"is_active"`
	Version       int      `json:"version" validate:"required,gte=1"`
}

type RoomPatchRequest struct {
	Name          *string   `json:"name" validate:"omitempty,min=2,max=120"`
	Address       *string   `json:"address" validate:"omitempty,min=5,max=500"`
	GenderType    *string   `json:"gender_type" validate:"omitempty,oneof=putra putri campur"`
	PricePerMonth *int64    `json:"price_per_month" validate:"omitempty,gte=1"`
	Facilities    *[]string `json:"facilities"`
	IsActive      *bool     `json:"is_active"`
	Version       int       `json:"version" validate:"required,gte=1"`
}

type RoomListQuery struct {
	Search     string
	GenderType string
	Facility   string
	MinPrice   int64
	MaxPrice   int64
	Sort       string
	Limit      int
	Cursor     string
}