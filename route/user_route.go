package route

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
)

func RegisterUserRoutes(router fiber.Router, userService service.UserService, ps *helper.PermissionSet) {
	users := router.Group("/users", middleware.RequireAuth)

	// @Summary		Daftar user
	// @Tags			user
	// @Produce		json
	// @Security		BearerAuth
	// @Param			page		query		int		false	"Halaman"
	// @Param			per_page	query		int		false	"Jumlah per halaman"
	// @Param			search		query		string	false	"Cari nama/email"
	// @Param			role		query		string	false	"Filter role"
	// @Success		200			{object}	model.WebResponse
	// @Failure		403			{object}	model.WebResponse
	// @Router			/users [get]
	users.Get("/", middleware.RequirePermission(ps, "user:list"), func(c *fiber.Ctx) error {
		q := model.ListQuery{
			Page:    c.QueryInt("page", 1),
			PerPage: c.QueryInt("per_page", 10),
			Search:  c.Query("search"),
			Role:    c.Query("role"),
		}

		list, total, appErr := userService.List(c.Context(), q)
		if appErr != nil {
			return appErr
		}

		return helper.SuccessWithMeta(c, 200, "daftar user", list, &model.Meta{
			Page:       q.Page,
			PerPage:    q.PerPage,
			TotalItems: total,
			TotalPages: (total + q.PerPage - 1) / q.PerPage,
		})
	})

	// @Summary		Ubah status aktif user
	// @Tags			user
	// @Accept			json
	// @Produce		json
	// @Security		BearerAuth
	// @Param			id		path		int		true	"User ID"
	// @Param			request	body		object{is_active=bool}	true	"Status baru"
	// @Success		200		{object}	model.WebResponse
	// @Failure		403		{object}	model.WebResponse
	// @Router			/users/{id}/status [patch]
	users.Patch("/:id/status", middleware.RequirePermission(ps, "user:update:any"), func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return helper.ErrValidation(fiber.Map{"id": "id tidak valid"})
		}

		var body struct {
			IsActive bool `json:"is_active"`
		}
		if err := c.BodyParser(&body); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		if appErr := userService.UpdateStatus(c.Context(), id, body.IsActive); appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "status user diperbarui", nil)
	})

	// @Summary		Ubah role user
	// @Tags			user
	// @Accept			json
	// @Produce		json
	// @Security		BearerAuth
	// @Param			id		path		int		true	"User ID"
	// @Param			request	body		object{role=string}	true	"Role baru"
	// @Success		200		{object}	model.WebResponse
	// @Failure		403		{object}	model.WebResponse
	// @Router			/users/{id}/role [put]
	users.Put("/:id/role", middleware.RequirePermission(ps, "role:assign"), func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return helper.ErrValidation(fiber.Map{"id": "id tidak valid"})
		}

		var body struct {
			Role string `json:"role"`
		}
		if err := c.BodyParser(&body); err != nil {
			return helper.ErrValidation(fiber.Map{"body": "format request tidak valid"})
		}

		if appErr := userService.UpdateRole(c.Context(), id, body.Role); appErr != nil {
			return appErr
		}

		return helper.Success(c, 200, "role user diperbarui", nil)
	})
}
