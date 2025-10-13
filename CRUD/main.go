package main

import (
	"CRUD/config"
	"CRUD/db"
	"CRUD/routes"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	app := fiber.New()
	config.InitEnv()
	db.InitMongo()
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:5173", // your React app URL
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
	}))
	routes.UserRoute(app)
	go func() {
		port := config.GetEnv("PORT")
		if port == "" {
			port = "3000"
		}
		log.Fatal(app.Listen(":" + port))
	}()

	// Wait for Ctrl+C or SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Close Mongo connection before exiting
	db.CloseMongo()
}
