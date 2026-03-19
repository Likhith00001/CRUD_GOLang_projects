package main

import (
	"student-crud/database"
	"student-crud/routes"
)

func main() {
	database.CreateDatabse()
	r := routes.StartRoutes()

	r.Run(":8080")
}
