package route

import (
	"github.com/gofiber/fiber/v2"
	swagger "github.com/gofiber/swagger"

	"github.com/ananda1farelas/sewakos-backend/config"
)

func RegisterSwagger(app *fiber.App) {
	if !config.Env.SwaggerEnabled {
		return
	}

	app.Get("/swagger/*", swagger.New(swagger.Config{
		URL: "/swagger/doc.json",
	}))
}
