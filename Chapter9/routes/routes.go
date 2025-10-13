package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/mayur777-ui/student-api/controllers"
)

func RegisterRouter(router *gin.Engine) {
	studentRouter := router.Group("/student")
	studentRouter.GET("/", controllers.AllStudent)
	studentRouter.POST("/", controllers.CreateStudent)
	studentRouter.DELETE("/:id", controllers.DeleteStudent)
	studentRouter.PATCH("/:id", controllers.EditStudent)
}
