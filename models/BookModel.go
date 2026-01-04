package models

type BooksModel struct {
	ID   uint64 `gorm:"primaryKey"`
	Name string
}
