package route

import (
	"github.com/ananda1farelas/sewakos-backend/app/model"
	"github.com/ananda1farelas/sewakos-backend/app/repository"
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/gofiber/fiber/v2"
	"strconv"
)

func RegisterReviewRoutes(api fiber.Router, svc *service.ReviewService, repos repository.ReviewRepository, ps *helper.PermissionSet) {
	g := api.Group("/rooms/:room_id/reviews")
	g.Get("/", middleware.RequirePermission(ps, "room:read"), func(c *fiber.Ctx) error {
		roomID, e := strconv.Atoi(c.Params("room_id"))
		if e != nil {
			return helper.ErrValidation(nil)
		}
		limit, _ := strconv.Atoi(c.Query("limit", "20"))
		rows, e := repos.FindByRoom(c.Context(), roomID, limit, 0)
		if e != nil {
			return e
		}
		return helper.Success(c, 200, "daftar ulasan", rows)
	})
	g.Post("/", middleware.RequirePermission(ps, "review:create"), func(c *fiber.Ctx) error {
		roomID, e := strconv.Atoi(c.Params("room_id"))
		if e != nil {
			return helper.ErrValidation(nil)
		}
		var req model.ReviewCreateRequest
		if e = c.BodyParser(&req); e != nil {
			return helper.ErrValidation(nil)
		}
		if errs := helper.ValidateStruct(req); len(errs) > 0 {
			return helper.ErrValidation(errs)
		}
		v, e := svc.Create(c.Context(), roomID, helper.GetUserID(c), req.Rating, req.Comment)
		if e != nil {
			return e
		}
		return helper.Success(c, 201, "ulasan berhasil dibuat", v)
	})
}
