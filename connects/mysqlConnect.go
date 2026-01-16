package connects

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	mysqlDSN := "torres:2xqGcet2UPfAGqAf@tcp(mysql.sqlpub.com:3306)/hello_mysql?charset=utf8mb4&parseTime=true"
	var err error
	db, err := gorm.Open(mysql.Open(mysqlDSN), &gorm.Config{
		// 禁止生成实体外键
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		panic(err)
	}
	DB = db
}
