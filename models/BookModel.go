package models

import (
	"fmt"

	"gorm.io/gorm"
)

type BooksModel struct {
	ID        uint64 `gorm:"primaryKey"`
	Name      string
	Amount    int
	DeletedAt gorm.DeletedAt
	// 声明BooksModel的外键是BookDetail的BookId
	BookDetail *BookDetail `gorm:"foreignKey:BookId"`
}

type BookDetail struct {
	ID uint64 `gorm:"primaryKey"`

	// 声明BookDetail的BookId是和BooksModel的ID关联的
	BookId     uint64
	BooksModel *BooksModel `gorm:"foreignKey:BookId"`
	Desc       string
	DeletedAt  gorm.DeletedAt
}

type BookName struct {
	Name string
}

type AliasBookName struct {
	// 映射结构体字段和数据库字段
	Label string `gorm:"column:name"`
}

type AmountGroupCount struct {
	Amount int
	Count  int
}

func (b *BooksModel) BeforeCreate(tx *gorm.DB) (err error) {
	fmt.Println("beforeCreate")
	return
}

func (b *BooksModel) BeforeUpdate(tx *gorm.DB) (err error) {
	fmt.Println("beforeUpdate")
	return
}

// 查到一个对象走一次
func (b *BooksModel) AfterFind(tx *gorm.DB) (err error) {
	fmt.Println("AfterFind")
	return
}
