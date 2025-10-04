package handlers

 (
	 "context"
	 "net/http"

	 "github.com/gofiber/fiber/v2"
	 "go.mongodb.org/mongo-driver/bson"
	 "go.mongodb.org/mongo-driver/bson/primitive"
	 "go.mongodb.org/mongo-driver/mongo"
	 "go.mongodb.org/mongo-driver/mongo/options"

	 "go-fiber-mongo/models"
 )

var newsCollection *mongo.Collection

func InitNewsHandler(collection *mongo.Collection) {
	newsCollection = collection
}

func CreateNews(c *fiber.Ctx) error {
	var news models.News
	if err := c.BodyParser(&news); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	news.ID = primitive.NewObjectID()
	_, err := newsCollection.InsertOne(context.Background(), news)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to create news"})
	}

	return c.Status(http.StatusCreated).JSON(news)
}

func GetNews(c *fiber.Ctx) error {
	cursor, err := newsCollection.Find(context.Background(), bson.M{})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch news"})
	}
	defer cursor.Close(context.Background())

	var newsList []models.News
	if err := cursor.All(context.Background(), &newsList); err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse news"})
	}

	return c.JSON(newsList)
}

func GetNewsByID(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var news models.News
	err = newsCollection.FindOne(context.Background(), bson.M{"_id": objID}).Decode(&news)
	if err != nil {
		return c.Status(http.StatusNotFound).JSON(fiber.Map{"error": "News not found"})
	}

	return c.JSON(news)
}

func UpdateNews(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	var news models.News
	if err := c.BodyParser(&news); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request"})
	}

	update := bson.M{
		"$set": news,
	}
	_, err = newsCollection.UpdateOne(context.Background(), bson.M{"_id": objID}, update)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update news"})
	}

	return c.JSON(fiber.Map{"message": "News updated successfully"})
}

func DeleteNews(c *fiber.Ctx) error {
	id := c.Params("id")
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid ID"})
	}

	_, err = newsCollection.DeleteOne(context.Background(), bson.M{"_id": objID})
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete news"})
	}

	return c.JSON(fiber.Map{"message": "News deleted successfully"})
}