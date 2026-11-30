package service

import (
	"context"
	"testing"
	"time"

	"github.com/ananda1farelas/sewakos-backend/app/model"
)

func newTestAuthService() AuthService {
	return NewAuthService(
		newFakeUserRepository(),
		newFakeTokenRepository(),
		"test-secret",
		15*time.Minute,
		720*time.Hour,
	)
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	ctx := context.Background()
	svc := newTestAuthService()

	registerReq := model.RegisterRequest{
		Name:     "Farrel",
		Email:    "farrel@mail.com",
		Password: "password123",
	}

	_, appErr := svc.Register(ctx, registerReq)
	if appErr != nil {
		t.Fatalf("Register() unexpected error: %v", appErr)
	}

	loginReq := model.LoginRequest{
		Email:    "farrel@mail.com",
		Password: "password123",
	}

	resp, appErr := svc.Login(ctx, loginReq)
	if appErr != nil {
		t.Fatalf("Login() unexpected error: %v", appErr)
	}

	if resp.AccessToken == "" || resp.RefreshToken == "" {
		t.Error("Login() expected tokens to be non-empty")
	}
}

func TestAuthService_LoginWrongPassword(t *testing.T) {
	ctx := context.Background()
	svc := newTestAuthService()

	svc.Register(ctx, model.RegisterRequest{
		Name:     "Farrel",
		Email:    "farrel@mail.com",
		Password: "password123",
	})

	_, appErr := svc.Login(ctx, model.LoginRequest{
		Email:    "farrel@mail.com",
		Password: "salahpassword",
	})

	if appErr == nil {
		t.Fatal("Login() expected error for wrong password, got nil")
	}
}

func TestAuthService_Me(t *testing.T) {
	ctx := context.Background()
	svc := newTestAuthService()

	resp, _ := svc.Register(ctx, model.RegisterRequest{
		Name:     "Farrel",
		Email:    "farrel@mail.com",
		Password: "password123",
	})

	me, appErr := svc.Me(ctx, resp.User.ID)
	if appErr != nil {
		t.Fatalf("Me() unexpected error: %v", appErr)
	}

	if me.Email != "farrel@mail.com" {
		t.Errorf("Me() email = %q, want %q", me.Email, "farrel@mail.com")
	}
}
