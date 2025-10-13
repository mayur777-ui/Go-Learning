package handlers

import (
	"CRUD/config"
	"CRUD/db"
	"CRUD/models"
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

type Loginuser struct {
	Email    string `json:"email" bson:"email"`
	Password string `json:"password" bson:"password"`
}

func GenerateJWT(userID primitive.ObjectID) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID.Hex(),
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // token expiry (3 days)
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.GetEnv("JWT_SECRET")))
}

func Register(c *fiber.Ctx) error {
	var user models.User

	if err := c.BodyParser(&user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if err := validate.Struct(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	user.CreatedAt = time.Now().Unix()

	collection := db.Client.Database("Cluster0").Collection("users")

	// Check if user already exists
	var existingUser models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": user.Email}).Decode(&existingUser)
	if err != nil && err == mongo.ErrNoDocuments {
		// Real DB error
		fmt.Println(err.Error())
		return c.Status(500).JSON(fiber.Map{"error": "db error"})
	}
	if err == nil {
		// Found a user with the same email
		return c.Status(400).JSON(fiber.Map{"error": "User already exists"})
	}
	hashpass, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to hash password"})
	}
	user.Password = string(hashpass)
	result, err := collection.InsertOne(context.TODO(), user)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to create user"})
	}

	id := result.InsertedID
	fmt.Print(id)
	oid, ok := id.(primitive.ObjectID)
	if !ok {
		return c.Status(500).JSON(fiber.Map{"error": "Invalid ID type"})
	}
	token, err := GenerateJWT(oid)

	if err != nil {
		fmt.Print(err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}
	return c.JSON(fiber.Map{"message": "User registered successfully", "token": token})
}

func Hello(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"message": "User hello"})
}

func Login(c *fiber.Ctx) error {
	var Loginuser Loginuser
	if err := c.BodyParser(&Loginuser); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON"})
	}
	if Loginuser.Email == "" || Loginuser.Password == "" {
		return c.Status(404).JSON(fiber.Map{"message": "eamil or password should be their"})
	}
	collection := db.Client.Database("Cluster0").Collection("users")

	var existingUser models.User
	err := collection.FindOne(context.TODO(), bson.M{"email": Loginuser.Email}).Decode(&existingUser)

	if err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "user not exist with given email"})
	}

	if bcrypt.CompareHashAndPassword([]byte(existingUser.Password), []byte(Loginuser.Password)) != nil {
		return c.Status(404).JSON(fiber.Map{"message": "password is incorrect"})
	}

	jwtToken, err := GenerateJWT(existingUser.ID)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate token"})
	}

	return c.Status(201).JSON(fiber.Map{"message": "User login successful", "user": existingUser, "token": jwtToken})
}
