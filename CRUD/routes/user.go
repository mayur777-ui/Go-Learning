package routes

import (
	"CRUD/handlers"
	"CRUD/middleware"

	"github.com/gofiber/fiber/v2"
)

func UserRoute(app *fiber.App) {

	app.Get("/user", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "success",
		})
	})

	userGroup := app.Group("/user")
	userGroup.Post("/register", handlers.Register)
	userGroup.Post("/login", handlers.Login)
	userGroup.Get("/hello", middleware.AuthMiddleware, handlers.Hello)
}
