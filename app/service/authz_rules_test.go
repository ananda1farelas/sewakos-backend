package service

import (
	"testing"

	"github.com/ananda1farelas/sewakos-backend/helper"
)

func TestCan(t *testing.T) {
	ps := helper.NewPermissionSet(map[string][]string{
		"admin":  {"user:list", "role:assign"},
		"tenant": {"rental:create"},
	})

	tests := []struct {
		name       string
		role       string
		permission string
		want       bool
	}{
		{"admin has user:list", "admin", "user:list", true},
		{"admin missing rental:create", "admin", "rental:create", false},
		{"tenant has rental:create", "tenant", "rental:create", true},
		{"unknown role fails closed", "ghost", "user:list", false},
		{"empty role fails closed", "", "user:list", false},
		{"empty permission fails closed", "admin", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Can(ps, tt.role, tt.permission)
			if got != tt.want {
				t.Errorf("Can(%q, %q) = %v, want %v", tt.role, tt.permission, got, tt.want)
			}
		})
	}
}
