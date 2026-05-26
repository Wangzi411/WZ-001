package middlewares

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

func Logger() fiber.Handler {
	return fiber.Logger()
}

func Recovery() fiber.Handler {
	return fiber.Recover()
}

func CORS() fiber.Handler {
	return fiber.CORS(fiber.CORSConfig{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}

func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Locals("requestId", c.IP())
		return c.Next()
	}
}

func Timeout(seconds int) fiber.Handler {
	timeout := time.Duration(seconds) * time.Second
	return fiber.Timeout(timeout)
}

func Security() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("X-Frame-Options", "DENY")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		return c.Next()
	}
}
