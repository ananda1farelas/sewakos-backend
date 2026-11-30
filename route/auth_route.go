package route

import (
	"github.com/gofiber/fiber/v2"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
)

func RegisterAuthRoutes(router fiber.Router, authService service.AuthService) {
	auth := router.Group("/auth")

	// @Summary		Register user baru
	// @Tags			auth
	// @Accept			json
	// @Produce		json
	// @Param			request	body		model.RegisterRequest	true	"Data registrasi"
	// @Success		201		{object}	model.AuthResponse
	// @Failure		400		{object}	model.WebResponse
	// @Failure		409		{object}	model.WebResponse
	// @Router			/auth/register [post]
	auth.Post("/register", func(c *fiber.Ctx) error {
		var req model.RegisterRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		resp, appErr := authService.Register(c.Context(), req)
		if appErr != nil {
			return appErr
		}

		return helper.Success(c, 201, "registrasi berhasil", resp)
	})

	// @Summary		Login user
	// @Tags			auth
	// @Accept			json
	// @Produce		json
	// @Param			request	body		model.LoginRequest	true	"Kredensial login"
	// @Success		200		{object}	model.AuthResponse
	// @Failure		401		{object}	model.WebResponse
	// @Failure		429		{object}	model.WebResponse
	// @Router			/auth/login [post]
	auth.Post("/login", middleware.LoginRateLimiter, func(c *fiber.Ctx) error {
		var req model.LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		resp, appErr := authService.Login(c.Context(), req)
		if appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "login berhasil", resp)
	})

	// @Summary		Refresh access token
	// @Tags			auth
	// @Accept			json
	// @Produce		json
	// @Param			request	body		model.RefreshRequest	true	"Refresh token"
	// @Success		200		{object}	model.AuthResponse
	// @Failure		401		{object}	model.WebResponse
	// @Router			/auth/refresh [post]
	auth.Post("/refresh", func(c *fiber.Ctx) error {
		var req model.RefreshRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		resp, appErr := authService.Refresh(c.Context(), req.RefreshToken)
		if appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "token diperbarui", resp)
	})

	// @Summary		Logout
	// @Tags			auth
	// @Accept			json
	// @Produce		json
	// @Param			request	body		model.RefreshRequest	true	"Refresh token"
	// @Success		200		{object}	model.WebResponse
	// @Router			/auth/logout [post]
	auth.Post("/logout", func(c *fiber.Ctx) error {
		var req model.RefreshRequest
		if err := c.BodyParser(&req); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		if appErr := authService.Logout(c.Context(), req.RefreshToken); appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "logout berhasil", nil)
	})

	// @Summary		Data user yang sedang login
	// @Tags			auth
	// @Produce		json
	// @Security		BearerAuth
	// @Success		200	{object}	model.UserResponse
	// @Failure		401	{object}	model.WebResponse
	// @Router			/auth/me [get]
	auth.Get("/me", middleware.RequireAuth, func(c *fiber.Ctx) error {
		userID := helper.GetUserID(c)

		resp, appErr := authService.Me(c.Context(), userID)
		if appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "data user", resp)
	})
}
