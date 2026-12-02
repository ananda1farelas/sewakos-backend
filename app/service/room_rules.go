package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/ananda1farelas/sewakos-backend/app/model"
)

var ErrInvalidRoom = errors.New("data kamar tidak valid")

func NormalizeFacilities(values []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range values {
		v = strings.Join(strings.Fields(strings.TrimSpace(v)), " ")
		if v == "" {
			continue
		}
		key := strings.ToLower(v)
		if !seen[key] {
			seen[key] = true
			out = append(out, v)
		}
	}
	return out
}
func ValidateRoom(v *model.Room) error {
	if strings.TrimSpace(v.Code) == "" || strings.TrimSpace(v.Name) == "" || v.PricePerMonth <= 0 {
		return ErrInvalidRoom
	}
	switch v.GenderType {
	case "putra", "putri", "campur":
	default:
		return ErrInvalidRoom
	}
	for _, r := range v.Code {
		if !(unicode.IsUpper(r) || unicode.IsDigit(r) || r == '-') {
			return ErrInvalidRoom
		}
	}
	v.Facilities = NormalizeFacilities(v.Facilities)
	return nil
}
func CanDeleteRoom(hasActiveRentals bool) bool { return !hasActiveRentals }
