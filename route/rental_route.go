package route

import (
	"strconv"

	"github.com/ananda1farelas/sewakos-backend/app/model"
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

	// GET /rentals/mine
	// Tenant melihat daftar penyewaan miliknya.
	g.Get(
		"/mine",
		middleware.RequirePermission(ps, "rental:read:own"),
		func(c *fiber.Ctx) error {
			query, err := parseRentalListQuery(c)
			if err != nil {
				return err
			}

			rentals, total, err := svc.Mine(
				c.Context(),
				helper.GetUserID(c),
				query,
			)
			if err != nil {
				return err
			}

			return rentalListResponse(
				c,
				"daftar penyewaan",
				rentals,
				total,
				query,
			)
		},
	)

	// GET /rentals/incoming
	// Owner melihat daftar penyewaan kamar miliknya.
	g.Get(
		"/incoming",
		middleware.RequirePermission(ps, "rental:read:own"),
		func(c *fiber.Ctx) error {
			query, err := parseRentalListQuery(c)
			if err != nil {
				return err
			}

			rentals, total, err := svc.Incoming(
				c.Context(),
				helper.GetUserID(c),
				query,
			)
			if err != nil {
				return err
			}

			return rentalListResponse(
				c,
				"daftar penyewaan masuk",
				rentals,
				total,
				query,
			)
		},
	)

	// GET /rentals/:id
	// Melihat detail penyewaan sesuai hak akses pengguna.
	g.Get(
		"/:id",
		requireRentalReadPermission(ps),
		func(c *fiber.Ctx) error {
			rentalID, err := c.ParamsInt("id")
			if err != nil {
				return helper.ErrValidation(nil)
			}

			rental, err := svc.Get(
				c.Context(),
				helper.GetUserID(c),
				helper.GetRole(c),
				rentalID,
			)
			if err != nil {
				return err
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"detail penyewaan",
				rental,
			)
		},
	)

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

			rental, err := svc.Submit(
				c.Context(),
				helper.GetUserID(c),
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

	// POST /rentals/:id/cancel
	// Tenant membatalkan pengajuan miliknya.
	g.Post(
		"/:id/cancel",
		middleware.RequirePermission(ps, "rental:cancel:own"),
		func(c *fiber.Ctx) error {
			rentalID, err := c.ParamsInt("id")
			if err != nil {
				return helper.ErrValidation(nil)
			}

			err = svc.Cancel(
				c.Context(),
				helper.GetUserID(c),
				rentalID,
			)
			if err != nil {
				return err
			}

			return helper.Success(
				c,
				fiber.StatusOK,
				"penyewaan berhasil dibatalkan",
				nil,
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

			rental, err := svc.Approve(
				c.Context(),
				helper.GetUserID(c),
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

			rental, err := svc.Reject(
				c.Context(),
				helper.GetUserID(c),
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

			rental, err := svc.End(
				c.Context(),
				helper.GetUserID(c),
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

// parseRentalListQuery membaca parameter filter dan pagination.
func parseRentalListQuery(c *fiber.Ctx) (model.RentalListQuery, error) {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return model.RentalListQuery{}, helper.ErrValidation(nil)
	}

	limit, err := strconv.Atoi(c.Query("limit", "20"))
	if err != nil || limit < 1 {
		return model.RentalListQuery{}, helper.ErrValidation(nil)
	}

	query := model.RentalListQuery{
		Status: c.Query("status"),
		Sort:   c.Query("sort", "created_at_desc"),
		Page:   page,
		Limit:  limit,
	}

	query.Normalize()

	return query, nil
}

// rentalListResponse membuat respons daftar penyewaan beserta metadata.
func rentalListResponse(
	c *fiber.Ctx,
	message string,
	rentals []model.Rental,
	total int,
	query model.RentalListQuery,
) error {
	totalPages := 0
	if total > 0 {
		totalPages = (total + query.Limit - 1) / query.Limit
	}

	meta := &model.Meta{
		Page:       query.Page,
		PerPage:    query.Limit,
		TotalPages: totalPages,
		TotalItems: total,
	}

	return helper.SuccessWithMeta(
		c,
		fiber.StatusOK,
		message,
		rentals,
		meta,
	)
}

// requireRentalReadPermission mengizinkan pengguna yang memiliki
// salah satu permission rental:read:own atau rental:read:any.
func requireRentalReadPermission(ps *helper.PermissionSet) fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := helper.GetRole(c)

		if role == "" {
			return helper.ErrUnauthorized("belum login")
		}

		if ps == nil ||
			(!ps.Has(role, "rental:read:own") &&
				!ps.Has(role, "rental:read:any")) {
			return helper.ErrForbidden("tidak memiliki akses")
		}

		return c.Next()
	}
}
