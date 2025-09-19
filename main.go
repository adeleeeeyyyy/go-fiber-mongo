package main

import (
	// "github.com/docker/docker/image/cache"
	"go-fiber-mongo/database"
	// "go-fiber-mongo/handlers"
	"time"
    "go-fiber-mongo/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
	// "go.mongodb.org/mongo-driver/x/mongo/driver/auth"
)

func main() {
    app := fiber.New()
    routes.SetupRoutes(app)
    app.Use(cache.New(cache.Config{
        Expiration: 30 * time.Second,
    }))
    // Connect Mongo
    database.ConnectMongo()

    app.Listen(":3000")
}
