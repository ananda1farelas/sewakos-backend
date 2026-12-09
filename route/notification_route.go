package route

import (
	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
)

func RegisterNotificationRoutes(
	router fiber.Router,
	notificationService service.NotificationService,
	inspector *asynq.Inspector,
	ps *helper.PermissionSet,
) {
	notifications := router.Group(
		"/notifications",
		middleware.RequireAuth,
	)

	// @Summary		Daftar notifikasi milik user
	// @Tags			notification
	// @Produce		json
	// @Security		BearerAuth
	// @Success		200	{object}	model.WebResponse
	// @Failure		401	{object}	model.WebResponse
	// @Failure		500	{object}	model.WebResponse
	// @Router		/notifications/mine [get]
	notifications.Get("/mine", func(c *fiber.Ctx) error {
		userID := helper.GetUserID(c)
		if userID <= 0 {
			return helper.ErrUnauthorized("belum login")
		}

		list, appErr := notificationService.Mine(c.Context(), userID)
		if appErr != nil {
			return appErr
		}

		return helper.Success(
			c,
			fiber.StatusOK,
			"daftar notifikasi",
			list,
		)
	})

	// @Summary		Statistik antrean notification worker
	// @Tags			admin
	// @Produce		json
	// @Security		BearerAuth
	// @Success		200	{object}	model.WebResponse
	// @Failure		401	{object}	model.WebResponse
	// @Failure		403	{object}	model.WebResponse
	// @Failure		500	{object}	model.WebResponse
	// @Router		/admin/queue [get]
	router.Get(
		"/admin/queue",
		middleware.RequireAuth,
		middleware.RequirePermission(ps, "queue:read"),
		func(c *fiber.Ctx) error {
			if inspector == nil {
				return helper.ErrInternal("queue inspector tidak tersedia")
			}

			queues, err := inspector.Queues()
			if err != nil {
				return helper.ErrInternal("gagal mengambil daftar antrean")
			}

			stats := make([]fiber.Map, 0, len(queues))

			for _, queue := range queues {
				info, err := inspector.GetQueueInfo(queue)
				if err != nil {
					return helper.ErrInternal("gagal mengambil statistik antrean")
				}

				stats = append(stats, fiber.Map{
					"queue": queue,
					"info":  info,
				})
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"statistik antrean",
				stats,
			)
		},
	)
}
