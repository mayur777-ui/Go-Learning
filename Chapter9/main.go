package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/mayur777-ui/student-api/config"
	"github.com/mayur777-ui/student-api/db"
	"github.com/mayur777-ui/student-api/routes"
)

func main() {
	fmt.Println("welcom to my api")
	config.LoadDotenv()
	db.Connect()
	defer db.CloseConnection()
	db.IndexEmail()
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Done it's good to go",
		})
	})
	routes.RegisterRouter(router)
	Port := config.GetEnv("PORT")
	router.Run(":" + Port)
}
