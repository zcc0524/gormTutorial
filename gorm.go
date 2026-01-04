package main

import (
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Books struct {
	ID   uint64 `gorm:"primaryKey"`
	Name string
}

func main3() {
	mysqlDSN := "torres:2xqGcet2UPfAGqAf@tcp(mysql.sqlpub.com:3306)/hello_mysql"
	db, err := gorm.Open(mysql.Open(mysqlDSN), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	log.Println(db)

	var books []Books
	db.Find(&books)
	log.Println(books)
}
