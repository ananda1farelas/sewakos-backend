package middleware

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
)

func RequirePermission(ps *helper.PermissionSet, permission string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := helper.GetRole(c)

		if role == "" {
			return helper.ErrUnauthorized("belum login")
		}

		if !service.Can(ps, role, permission) {
			return helper.ErrForbidden("tidak memiliki akses")
		}

		return c.Next()
	}
}
