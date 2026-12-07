package route

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/config"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

func TestUserRoute_Forbidden(t *testing.T) {
	config.Env = &config.Config{JWTSecret: "test-secret"}

	app := config.NewFiberApp()

	ps := helper.NewPermissionSet(map[string][]string{
		"tenant": {}, // tenant gak punya user:list
	})

	RegisterUserRoutes(app, nil, ps)

	token, err := helper.GenerateAccessToken(1, "tenant", config.Env.JWTSecret, 15*time.Minute)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/users/", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error: %v", err)
	}

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}
}
