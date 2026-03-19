package database

import (
	"fmt"
	"log"
	"student-crud/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func CreateDatabse() {
	dsn := "host=localhost user=postgres password=Likhith dbname=studentdb port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Data base connection failed", err.Error())
	}
	fmt.Println("data base connected sucssefully")

	db.AutoMigrate(&models.Student{})

	DB = db
}
