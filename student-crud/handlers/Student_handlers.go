package handlers

import (
	"net/http"
	"strconv"
	"student-crud/models"
	"student-crud/service"

	"github.com/gin-gonic/gin"
)

func CreateStudent(g *gin.Context) {
	var student models.Student

	if err := g.ShouldBindJSON(&student); err != nil {
		g.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
		})
	}
	err := service.CreateStudent(&student)

	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create student",
		})
		return
	}
	g.JSON(http.StatusCreated, student)
}

func GetStudents(g *gin.Context) {
	student, err := service.GetAllStudents()
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"Error": "error fetching student data",
		})
	}
	g.JSON(http.StatusCreated, student)
}

func GetStudentbyId(g *gin.Context) {
	id := g.Param("id")
	student, err := service.GetStudentbyId(id)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Error fetching student Data",
		})
	}
	g.JSON(http.StatusFound, student)
}

func UpdatebyId(g *gin.Context) {
	id := g.Param("id")

	var student models.Student

	if err := g.ShouldBindJSON(&student); err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"Error": "No data found to update",
		})
	}

	err := service.UpdatebyId(id, &student)

	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"Error": "No update done",
		})
	}

	intId, _ := strconv.ParseInt(id, 10, 0)

	student.Id = uint(intId)

	g.JSON(http.StatusOK, gin.H{
		"Data":    student,
		"message": "updated succesfully",
	})

}

func DeletebyId(g *gin.Context) {
	id := g.Param("id")
	student, err := service.DeletebyId(id)
	if err != nil {
		g.JSON(http.StatusInternalServerError, gin.H{
			"Error": "Error in Deleting student Data",
		})
	}
	g.JSON(http.StatusOK, gin.H{
		"DATA":    student,
		"Message": "deleted Succefully",
	})
}
