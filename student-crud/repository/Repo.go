package repository

import (
	"student-crud/database"
	"student-crud/models"
)

func CreateStudent(student *models.Student) error {
	result := database.DB.Create(student)

	return result.Error
}

func GetAllStudents() ([]models.Student, error) {
	var student []models.Student
	result := database.DB.Find(&student)
	return student, result.Error
}

func GetStudentbyId(id string) ([]models.Student, error) {
	var student []models.Student
	result := database.DB.First(&student, id)
	return student, result.Error
}

func DeletebyId(id string) ([]models.Student, error) {
	var student []models.Student
	result1 := database.DB.First(&student, id)
	a := result1.Error
	if result1.Error != nil {
		a = result1.Error
	}
	result := database.DB.Delete(&models.Student{}, id)
	a = result.Error
	return student, a
}

func UpdatebyId(id string, student *models.Student) error {
	result := database.DB.Model(models.Student{}).Where("id = ?", id).Updates(student)

	return result.Error
}
