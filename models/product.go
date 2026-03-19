package models

import "time"

type Product struct {
	Id          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug" gorm:"unique"`
	Description string         `json:"description" gorm:"type:text"`
	Price       float64        `json:"price"`
	Stock       int            `json:"stock"`
	Category    Category       `json:"category" gorm:"ForeignKey:CategoryId"`
	CategoryId  uint           `json:"category_id"`
	Images      []ProductImage `json:"images" gorm:"foreignkey:ProductId"`
	Review      []Review       `json:"review" gorm:"foreignkey:ProductId"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}
