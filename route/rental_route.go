package route

import (
	"strconv"

	"github.com/ananda1farelas/sewakos-backend/app/service"
	"github.com/ananda1farelas/sewakos-backend/helper"
	"github.com/ananda1farelas/sewakos-backend/middleware"
	"github.com/gofiber/fiber/v2"
)

// RegisterRentalRoutes mendaftarkan endpoint penyewaan.
func RegisterRentalRoutes(
	api fiber.Router,
	svc *service.RentalService,
	ps *helper.PermissionSet,
) {
	g := api.Group("/rentals")

	// POST /rentals
	// Tenant membuat pengajuan penyewaan.
	g.Post(
		"/",
		middleware.RequirePermission(ps, "rental:create"),
		func(c *fiber.Ctx) error {
			var req service.RentalSubmitRequest

			if err := c.BodyParser(&req); err != nil {
				return helper.ErrValidation(nil)
			}

			tenantID := helper.GetUserID(c)

			rental, err := svc.Submit(
				c.Context(),
				tenantID,
				req,
			)
			if err != nil {
				return err
			}

			c.Set(
				"Location",
				"/api/v1/rentals/"+strconv.Itoa(rental.ID),
			)

			return helper.Success(
				c,
				fiber.StatusCreated,
				"pengajuan penyewaan berhasil dibuat",
				rental,
			)
		},
	)

	// POST /rentals/:id/approve
	// Owner menyetujui pengajuan.
	g.Post(
		"/:id/approve",
		middleware.RequirePermission(ps, "rental:decide"),
		func(c *fiber.Ctx) error {
			rentalID, err := c.ParamsInt("id")
			if err != nil {
				return helper.ErrValidation(nil)
			}

			ownerID := helper.GetUserID(c)

			rental, err := svc.Approve(
				c.Context(),
				ownerID,
				rentalID,
			)
			if err != nil {
				return err
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"pengajuan penyewaan berhasil disetujui",
				rental,
			)
		},
	)

	// POST /rentals/:id/reject
	// Owner menolak pengajuan.
	g.Post(
		"/:id/reject",
		middleware.RequirePermission(ps, "rental:decide"),
		func(c *fiber.Ctx) error {
			rentalID, err := c.ParamsInt("id")
			if err != nil {
				return helper.ErrValidation(nil)
			}

			var req service.RentalRejectRequest
			if err := c.BodyParser(&req); err != nil {
				return helper.ErrValidation(nil)
			}

			ownerID := helper.GetUserID(c)

			rental, err := svc.Reject(
				c.Context(),
				ownerID,
				rentalID,
				req,
			)
			if err != nil {
				return err
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"pengajuan penyewaan berhasil ditolak",
				rental,
			)
		},
	)

	// POST /rentals/:id/end
	// Owner mengakhiri penyewaan.
	g.Post(
		"/:id/end",
		middleware.RequirePermission(ps, "rental:decide"),
		func(c *fiber.Ctx) error {
			rentalID, err := c.ParamsInt("id")
			if err != nil {
				return helper.ErrValidation(nil)
			}

			ownerID := helper.GetUserID(c)

			rental, err := svc.End(
				c.Context(),
				ownerID,
				rentalID,
			)
			if err != nil {
				return err
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"penyewaan berhasil diakhiri",
				rental,
			)
		},
	)
}
