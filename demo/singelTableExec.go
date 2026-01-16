package main

import (
	"gorm/connects"
	"gorm/models"
	"log"

	"gorm.io/gorm"
)

func migrate() {
	connects.InitDB()
	connects.DB.AutoMigrate(&models.BooksModel{})
	connects.DB.AutoMigrate(&models.BookDetail{})
}

func find() {
	connects.InitDB()
	var books []models.BooksModel
	connects.DB.Find(&books)
	log.Println(books)
}

func take() {
	connects.InitDB()
	var book models.BooksModel
	connects.DB.Take(&book, 2)
	log.Println(book)

}

func first() {
	connects.InitDB()
	var book models.BooksModel
	connects.DB.Debug().First(&book)
	log.Println(book)
}

func last() {
	connects.InitDB()
	var book models.BooksModel
	connects.DB.Debug().Last(&book)
	log.Println(book)
}

func save() {
	connects.InitDB()
	var book models.BooksModel
	// 带主键，已经存在会更新
	// book.ID = 2
	book.Name = "GORM Book2"
	connects.DB.Save(&book)
	log.Println(book)
}

func update() {
	connects.InitDB()
	var book = models.BooksModel{ID: 2}
	connects.DB.Model(&book).Update("name", "GORM Book4")
	log.Println(book)
}

// updateColumn bforeUpdate will not be called
func updateColumn() {
	connects.InitDB()
	var book = models.BooksModel{ID: 2}
	connects.DB.Model(&book).UpdateColumn("name", "GORM Book5")
	log.Println(book)
}

// updates 方法 使用结构体不会更新0值，使用map可以更新0值
func updates() {
	connects.InitDB()
	var book = models.BooksModel{ID: 2}
	// connects.DB.Model(&book).Updates(models.BooksModel{Amount: 0})
	connects.DB.Model(&book).Updates(map[string]interface{}{"amount": 0})
	log.Println(book)
}

// gorm.Expr 可以在原值上进行操作
func expr() {
	connects.InitDB()
	var book = models.BooksModel{ID: 2}
	connects.DB.Model(&book).Update("amount", gorm.Expr("amount + ?", 1))
	log.Println(book)
}

func delete() {
	connects.InitDB()
	var book = models.BooksModel{ID: 5}
	connects.DB.Delete(&book)
	log.Println(book)

	connects.DB.Delete(&models.BooksModel{}, 4)
}

func softAndHardDelete() {
	connects.InitDB()
	// 添加了软删除字段 DeletedAt 删除操作会更新该字段
	// var book = models.BooksModel{ID: 1}
	// connects.DB.Delete(&book)
	// 软删除后查询不到
	var book models.BooksModel
	err := connects.DB.Debug().Take(&book, "id = ?", 1).Error
	if err != nil {
		log.Println("111111111111")
		log.Println(err.Error())
	}
	// 添加unscoped 可以查询到软删除的记录
	var book2 models.BooksModel
	err = connects.DB.Debug().Unscoped().Find(&book2, "id = ?", 1).Error
	if err != nil {
		log.Println("22222222222")
		log.Println(err.Error())
	}
	// log.Println(book)
	log.Println(book2)

	// 硬删除
	err = connects.DB.Model(&models.BooksModel{}).Debug().Unscoped().Delete("id = ?", 1).Error
	if err != nil {
		log.Println("33333333333")
		log.Println(err.Error())
	}

	// connects.DB.Delete(&models.BooksModel{}, 4)
}

func where() {
	connects.InitDB()

	var book models.BooksModel
	connects.DB.Where("name like ?", "%GORM%").Find(&book)
	log.Println(book)
	log.Println("`-----------------`")
	// 结构体查询会忽略0值
	var book2 models.BooksModel
	connects.DB.Debug().Where(&models.BooksModel{Amount: 0}).Find(&book2)
	log.Println(book2)

	// map类型不会忽略0值
	var books []models.BooksModel
	connects.DB.Debug().Where(map[string]interface{}{"amount": 0}).Find(&books)
	log.Println(books)
}

func scan() {
	connects.InitDB()
	var bookNames []string
	connects.DB.Model(models.BooksModel{}).Select("name").Scan(&bookNames)
	log.Println(bookNames)

	var bookNames2 []string
	connects.DB.Model(models.BooksModel{}).Distinct("name").Pluck("name", &bookNames2)
	log.Println(bookNames2)

	var books []models.BookName
	connects.DB.Model(models.BooksModel{}).Scan(&books)
	log.Println(books)

	var booksAlias []models.AliasBookName
	connects.DB.Model(models.BooksModel{}).Scan(&booksAlias)
	log.Println(booksAlias)

	var amountGroupCount []models.AmountGroupCount
	connects.DB.Model(models.BooksModel{}).Group("amount").Select("amount", "count(1) as count").Scan(&amountGroupCount)
	log.Println(amountGroupCount)

}

// 可复用的sql
func amountEq3(tx *gorm.DB) *gorm.DB {
	return tx.Where("amount = ?", 3)
}

// 支持传参
func nameIn(nameList ...string) func(tx *gorm.DB) *gorm.DB {
	return func(tx *gorm.DB) *gorm.DB {
		return tx.Where("name in ? ", nameList)
	}
}

func scope() {

	connects.InitDB()
	var book models.BooksModel
	connects.DB.Scopes(amountEq3).Take(&book)
	log.Println(book)

	var books []models.BooksModel
	connects.DB.Scopes(nameIn("2", "3")).Find(&books)
	log.Println(books)
}

func main3() {
	migrate()
	// find()
	// take()
	// first()
	// last()
	// save()
	// update()
	// updateColumn()
	// updates()
	// expr()
	// delete()
	// where()
	// scan()
	// scope()
}
