package controllers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mayur777-ui/student-api/db"
	"github.com/mayur777-ui/student-api/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func AllStudent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cursor, err := db.Client.Database("student_db").Collection("students").Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var students []models.Student
	cursor.All(ctx, &students)
	c.JSON(http.StatusOK, students)
}

func CreateStudent(c *gin.Context) {
	var newStudent models.Student
	if err := c.ShouldBindBodyWithJSON(&newStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	fmt.Println(newStudent)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := db.Client.Database("student_db").Collection("students").InsertOne(ctx, newStudent)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create student"})
		return
	}
	newStudent.ID = res.InsertedID.(primitive.ObjectID)
	c.JSON(http.StatusOK, newStudent)
}

func DeleteStudent(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// var student models.Student
	// err = db.Client.Database("student_db").Collection("students").FindOne(ctx, bson.M{"_id": objID}).Decode(&student)
	// if err != nil {
	// 	c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
	// 	return
	// }
	result, err := db.Client.Database("student_db").Collection("students").DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {

		c.JSON(500, gin.H{"error": "Failed to delete student"})
		return
	}
	if result.DeletedCount == 0 {
		c.JSON(404, gin.H{"error": "Student not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "deleted successfully",
	})
}

func EditStudent(c *gin.Context) {
	idParam := c.Param("id")
	objID, err := primitive.ObjectIDFromHex(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var updateData struct {
		Name  *string `json:"name"`
		Class *string `json:"class"`
		Email *string `json:"email"`
	}
	if err := c.BindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	update := bson.M{}
	if updateData.Name != nil {
		update["name"] = *updateData.Name
	}
	if updateData.Class != nil {
		update["class"] = *updateData.Class
	}
	if updateData.Email != nil {
		update["email"] = *updateData.Email
	}

	if len(update) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No fields to update"})
		return
	}
	res, err := db.Client.Database("student_db").Collection("students").UpdateOne(
		ctx,
		bson.M{"_id": objID},   // filter by _id
		bson.M{"$set": update}, // update fields
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if res.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Student not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Student updated successfully"})
}
