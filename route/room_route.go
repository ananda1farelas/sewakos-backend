package route

import (
	"strconv"

	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoomRoutes(api fiber.Router, svc *service.RoomService, ps *helper.PermissionSet) {
	g := api.Group("/rooms")

	g.Get("/", middleware.RequireAuth, middleware.RequirePermission(ps, "room:read"), func(c *fiber.Ctx) error {
		q := model.RoomListQuery{
			Search:     c.Query("search"),
			GenderType: c.Query("gender_type"),
			Facility:   c.Query("facility"),
			Sort:       c.Query("sort"),
		}
		q.MinPrice, _ = strconv.ParseInt(c.Query("min_price"), 10, 64)
		q.MaxPrice, _ = strconv.ParseInt(c.Query("max_price"), 10, 64)
		q.Limit, _ = strconv.Atoi(c.Query("limit"))

		rows, total, err := svc.List(c.Context(), q)
		if err != nil {
			return err
		}

		return helper.Success(c, 200, "daftar kamar", fiber.Map{
			"items": rows,
			"total": total,
		})
	})

	g.Get("/:id", middleware.RequireAuth, middleware.RequirePermission(ps, "room:read"), func(c *fiber.Ctx) error {
		id, e := c.ParamsInt("id")
		if e != nil {
			return helper.ErrValidation(nil)
		}

		v, e := svc.Get(c.Context(), id)
		if e != nil {
			return e
		}

		return helper.Success(c, 200, "detail kamar", v)
	})

	g.Post("/", middleware.RequireAuth, middleware.RequirePermission(ps, "room:create"), func(c *fiber.Ctx) error {
		var req model.RoomCreateRequest
		if e := c.BodyParser(&req); e != nil {
			return helper.ErrValidation(nil)
		}

		if errs := helper.ValidateStruct(req); len(errs) > 0 {
			return helper.ErrValidation(errs)
		}

		userID := helper.GetUserID(c)
		v, e := svc.Create(c.Context(), userID, req)
		if e != nil {
			return e
		}

		c.Set("Location", "/api/v1/rooms/"+strconv.Itoa(v.ID))
		return helper.Success(c, 201, "kamar berhasil dibuat", v)
	})

	g.Delete("/:id", middleware.RequireAuth, middleware.RequirePermission(ps, "room:delete:own"), func(c *fiber.Ctx) error {
		id, e := c.ParamsInt("id")
		if e != nil {
			return helper.ErrValidation(nil)
		}

		if e = svc.Delete(c.Context(), helper.GetUserID(c), id); e != nil {
			return e
		}

		return helper.Success(c, 200, "kamar berhasil dihapus", nil)
	})
}
