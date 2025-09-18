package main

import (
    "github.com/gofiber/fiber/v2"

    "go-fiber-mongo/database"
    "go-fiber-mongo/handlers"
)

func main() {
    app := fiber.New()

    // Connect Mongo
    database.ConnectMongo()

    // Set collection setelah DB connect
    handlers.SetUserCollection(database.DB)

    // Routes
    app.Post("/users", handlers.CreateUser)
    app.Get("/users", handlers.GetUsers)
    app.Get("/users/:id", handlers.GetUser)

    app.Listen(":3000")
}
