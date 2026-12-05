package route

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ananda1farelas/sewakos-backend/config"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/gofiber/fiber/v2"
)

func TestRentalRoute_Forbidden(t *testing.T) {
	app := config.NewFiberApp()

	// Tenant tidak memiliki permission rental apa pun.
	ps := helper.NewPermissionSet(map[string][]string{
		"tenant": {},
	})

	// Simulasikan user yang sudah login.
	app.Use(func(c *fiber.Ctx) error {
		helper.SetAuthLocals(c, 1, "tenant")
		return c.Next()
	})

	RegisterRentalRoutes(app, nil, ps)

	tests := []struct {
		name   string
		method string
		path   string
	}{
		{
			name:   "submit rental",
			method: http.MethodPost,
			path:   "/rentals/",
		},
		{
			name:   "approve rental",
			method: http.MethodPost,
			path:   "/rentals/1/approve",
		},
		{
			name:   "reject rental",
			method: http.MethodPost,
			path:   "/rentals/1/reject",
		},
		{
			name:   "end rental",
			method: http.MethodPost,
			path:   "/rentals/1/end",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test() error: %v", err)
			}

			if resp.StatusCode != http.StatusForbidden {
				t.Errorf(
					"expected %d, got %d",
					http.StatusForbidden,
					resp.StatusCode,
				)
			}
		})
	}
}

func TestRentalRoute_InvalidID(t *testing.T) {
	app := config.NewFiberApp()

	ps := helper.NewPermissionSet(map[string][]string{
		"owner": {"rental:decide"},
	})

	app.Use(func(c *fiber.Ctx) error {
		helper.SetAuthLocals(c, 1, "owner")
		return c.Next()
	})

	RegisterRentalRoutes(app, nil, ps)

	tests := []struct {
		name string
		path string
	}{
		{
			name: "approve invalid id",
			path: "/rentals/abc/approve",
		},
		{
			name: "reject invalid id",
			path: "/rentals/abc/reject",
		},
		{
			name: "end invalid id",
			path: "/rentals/abc/end",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tt.path, nil)

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test() error: %v", err)
			}

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}

func TestRentalRoute_InvalidBody(t *testing.T) {
	tests := []struct {
		name string
		role string
		perm string
		path string
	}{
		{
			name: "submit invalid body",
			role: "tenant",
			perm: "rental:create",
			path: "/rentals/",
		},
		{
			name: "reject invalid body",
			role: "owner",
			perm: "rental:decide",
			path: "/rentals/1/reject",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := config.NewFiberApp()

			ps := helper.NewPermissionSet(map[string][]string{
				tt.role: {tt.perm},
			})

			app.Use(func(c *fiber.Ctx) error {
				helper.SetAuthLocals(c, 1, tt.role)
				return c.Next()
			})

			RegisterRentalRoutes(app, nil, ps)

			req := httptest.NewRequest(
				http.MethodPost,
				tt.path,
				strings.NewReader("{invalid json"),
			)
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("app.Test() error: %v", err)
			}

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400, got %d", resp.StatusCode)
			}
		})
	}
}
