package repository

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

type roomCursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        int       `json:"id"`
}

func encodeRoomCursor(t time.Time, id int) string {
	b, _ := json.Marshal(roomCursor{t, id})
	return base64.RawURLEncoding.EncodeToString(b)
}
func decodeRoomCursor(s string) (*roomCursor, error) {
	if s == "" {
		return nil, nil
	}
	b, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil {
		return nil, errors.New("cursor tidak valid")
	}
	var c roomCursor
	if e = json.Unmarshal(b, &c); e != nil || c.ID < 1 || c.CreatedAt.IsZero() {
		return nil, errors.New("cursor tidak valid")
	}
	return &c, nil
}