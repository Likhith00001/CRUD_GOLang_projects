package config

import (
	"User_Auth/models"
	"fmt"
	"log"
	"os"

	"gorm.io/gorm"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
)

var DB *gorm.DB

func ConnectDB() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("connection to env failed")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("data base connection failed", err )
	}
	DB = db
	fmt.Println("Dta base connection succesfull")
}

func Migrate() {
	DB.AutoMigrate(&models.User{})
}
