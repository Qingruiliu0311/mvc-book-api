package model

import "gorm.io/gorm"

type Book struct {
	gorm.Model
	Title  string  `json:"title" binding:"required"`
	Author string  `json:"author" binding:"required"`
	Price  float64 `json:"price" binding:"required,gt=0"`
	IsSale *bool   `json:"is_sale"`
}
