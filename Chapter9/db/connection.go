package db

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mayur777-ui/student-api/config"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

func Connect() {
	mongo_url := config.GetEnv("MONGO_URI")
	server_api := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().ApplyURI(mongo_url).SetServerAPIOptions(server_api)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		log.Println("connecting is unsuccessfull", err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping error: %v", err.Error())
	}
	fmt.Println("Connected to MongoDB!")
	Client = client
}

func CloseConnection() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := Client.Disconnect(ctx); err != nil {
		log.Fatalf("MongoDB connection error: %v", err)
	} else {
		fmt.Printf("ok connection is close")
	}
}

func IndexEmail() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db := Client.Database("student_db")
	studentCollection := db.Collection("students")

	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("unique_email_idx"),
	}
	_, err := studentCollection.Indexes().CreateOne(ctx, indexModel)
	if err != nil {
		log.Fatalf("Failed to create unique index on email: %v", err)
	}
	log.Println("Unique index on email field ensured")
}
