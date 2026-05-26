package routes

import (
	"merchant-product-workflow/src/controllers"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	controller := controllers.NewProductController()
	controller.RegisterRoutes(app)
}
