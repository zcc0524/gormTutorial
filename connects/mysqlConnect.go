package connects

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	mysqlDSN := "torres:2xqGcet2UPfAGqAf@tcp(mysql.sqlpub.com:3306)/hello_mysql"
	var err error
	db, err := gorm.Open(mysql.Open(mysqlDSN), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	DB = db
}
