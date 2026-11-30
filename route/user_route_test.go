package route

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"

	"github.com/ananda1farelas/sewakos-backend/helper"
)

type stubUserService struct{}

func (s *stubUserService) List(ctx interface{}, q interface{}) (interface{}, int, *helper.AppError) {
	return nil, 0, nil
}
func (s *stubUserService) UpdateStatus(ctx interface{}, id int, isActive bool) *helper.AppError {
	return nil
}
func (s *stubUserService) UpdateRole(ctx interface{}, id int, role string) *helper.AppError {
	return nil
}

func TestUserRoute_Forbidden(t *testing.T) {
	app := fiber.New()

	ps := helper.NewPermissionSet(map[string][]string{
		"tenant": {}, // tenant gak punya user:list
	})

	app.Use(func(c *fiber.Ctx) error {
		helper.SetAuthLocals(c, 1, "tenant")
		return c.Next()
	})

	RegisterUserRoutes(app, nil, ps)

	req := httptest.NewRequest(http.MethodGet, "/users/", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test() error: %v", err)
	}

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403, got %d", resp.StatusCode)
	}
}
