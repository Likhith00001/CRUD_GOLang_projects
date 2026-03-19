package service

import (
	"student-crud/models"
	"student-crud/repository"
)

func CreateStudent(student *models.Student) error {
	return repository.CreateStudent(student)
}

func GetAllStudents() ([]models.Student, error) {
	return repository.GetAllStudents()

}
func DeletebyId(id string) ([]models.Student, error) {
	return repository.DeletebyId(id)
}

func GetStudentbyId(id string) ([]models.Student, error) {
	return repository.GetStudentbyId(id)
}

func UpdatebyId(id string, student *models.Student) error {
	return repository.UpdatebyId(id, student)
}
