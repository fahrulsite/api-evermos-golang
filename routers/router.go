package routers

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App) {
	//Testing grubing route
	api := app.Group("/api/v1")

	api.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Welcome to the API",
		})
	})

	api.Get("/users", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Users",
		})
	})
}
