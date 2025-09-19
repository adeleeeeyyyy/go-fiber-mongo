package routes

import (
	"go-fiber-mongo/handlers"
	jwtware "github.com/gofiber/jwt/v3"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	auth := app.Group("/auth")
    auth.Post("/register", handlers.Register)
    auth.Post("/login", handlers.Login)

	api := app.Group("/api")
	api.Use(jwtware.New(jwtware.Config{
		SigningKey: []byte("himro3344"),
		ContextKey: "user",
	}))

	api.Get("/profile", handlers.Profile)
}