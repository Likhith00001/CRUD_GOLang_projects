package routes

import (
	"student-crud/handlers"

	"github.com/gin-gonic/gin"
)

func StartRoutes() *gin.Engine {
	r := gin.Default()
	r.POST("/student", handlers.CreateStudent)
	r.GET("/student", handlers.GetStudents)
	r.GET("/student/:id", handlers.GetStudentbyId)
	r.DELETE("/student/:id", handlers.DeletebyId)
	r.PUT("/status/:id", handlers.UpdatebyId)

	return r
}
