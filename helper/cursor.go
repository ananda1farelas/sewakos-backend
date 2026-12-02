package helper

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"time"
)

type Cursor struct {
	CreatedAt time.Time `json:"created_at"`
	ID        int       `json:"id"`
}

func EncodeCursor(c Cursor) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}
func DecodeCursor(value string) (*Cursor, error) {
	if value == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, errors.New("cursor tidak valid")
	}
	var c Cursor
	if err := json.Unmarshal(b, &c); err != nil || c.ID < 1 || c.CreatedAt.IsZero() {
		return nil, errors.New("cursor tidak valid")
	}
	return &c, nil
}