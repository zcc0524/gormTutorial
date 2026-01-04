package main

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

func main2() {
	db, err := sql.Open("mysql", "torres:2xqGcet2UPfAGqAf@tcp(mysql.sqlpub.com:3306)/hello_mysql")
	if err != nil {
		panic(err)
	}
	defer db.Close()
	log.Println(db)

	res, err := db.Exec("INSERT INTO books (name) VALUES (?)", "张三")
	if err != nil {
		panic(err)
	}
	log.Println(res)

}
