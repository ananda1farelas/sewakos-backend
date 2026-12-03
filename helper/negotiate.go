package helper

import (
	"github.com/gofiber/fiber/v2"
	"strings"
)

func Negotiate(c *fiber.Ctx) (string, error) {
	accept := strings.ToLower(c.Get("Accept"))
	if accept == "" || strings.Contains(accept, "*/*") || strings.Contains(accept, "application/json") {
		return "json", nil
	}
	if strings.Contains(accept, "text/csv") {
		return "csv", nil
	}
	return "", NewAppError(CodeNotAcceptable, "format response tidak didukung", 406, nil)
}
