package main

import (
	"gorm/connects"
	"gorm/models"
)

func main() {
	connects.InitDB()
	connects.DB.AutoMigrate(&models.BooksModel{})
}
