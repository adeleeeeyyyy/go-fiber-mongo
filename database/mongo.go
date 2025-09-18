package database

import (
    "context"
    "log"
    "os"
    "time"

    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

var DB *mongo.Database

func ConnectMongo() {
    mongoURI := os.Getenv("MONGO_URI") // ambil dari docker-compose
    if mongoURI == "" {
        mongoURI = "mongodb://localhost:27017/mydb" // default kalau lokal
    }

    client, err := mongo.NewClient(options.Client().ApplyURI(mongoURI))
    if err != nil {
        log.Fatal(err)
    }

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    err = client.Connect(ctx)
    if err != nil {
        log.Fatal(err)
    }

    // Ambil DB dari URI
    DB = client.Database("mydb")
    log.Println("Connected to MongoDB:", mongoURI)
}
