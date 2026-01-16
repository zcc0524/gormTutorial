package main

import (
	"encoding/json"
	"gorm/connects"
	"gorm/models"
	"log"

	"gorm.io/gorm"
)

func migrateLog() {
	connects.InitDB()
	connects.DB.AutoMigrate(&models.LogModel{})
}

func insertLog() {
	connects.InitDB()
	connects.DB.Create(&models.LogModel{
		Title: "log1",
		Level: models.LevelDebug,
	})
	connects.DB.Create(&models.LogModel{
		Title: "log2",
		Level: models.LevelInfo,
	})
}

func getLogs() {
	connects.InitDB()
	var logs []models.LogModel
	connects.DB.Debug().Find(&logs)
	jsonLogs, _ := json.Marshal(logs)
	log.Println(string(jsonLogs))
}

func oneToOne() {
	connects.InitDB()
	connects.DB.Create(&models.BooksModel{
		Name:   "gogogo",
		Amount: 100,
		BookDetail: &models.BookDetail{
			Desc: "Jinzhu",
		},
	})
}

func oneToOneQuery() {
	connects.InitDB()
	var book models.BooksModel
	connects.DB.Debug().Preload("BookDetail").Take(&book, "name = ?", "gogogo")
	log.Println(book)
}

func transaction() {
	connects.InitDB()
	var book1 = &models.BooksModel{ID: 2}
	var book2 = &models.BooksModel{ID: 3}

	// 自动事务
	connects.DB.Transaction(func(tx *gorm.DB) error {
		err := tx.Model(book1).Update("amount", gorm.Expr("amount + ?", 1000)).Error
		if err != nil {
			return err
		}
		// panic("rollback")
		err = tx.Model(book2).Update("amount", gorm.Expr("amount - ?", 1000)).Error
		if err != nil {
			return err
		}
		return nil
	})

	// 手动事务
	tx := connects.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	err := tx.Model(book1).Update("amount", gorm.Expr("amount + ?", 1000)).Error
	if err != nil {
		tx.Rollback()
	}
	err = tx.Model(book2).Update("amount", gorm.Expr("amount - ?", 1000)).Error
	if err != nil {
		tx.Rollback()
	}
	tx.Commit()

}

func main() {
	// migrateLog()
	// insertLog()
	// getLogs()
	// oneToOne()
	// oneToOneQuery()
	transaction()
}
