package main

import (
	"api-evermos-golang/routers"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	routers.SetupRoutes(app)
	app.Listen(":8000")
}
