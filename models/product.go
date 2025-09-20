package models

import "gorm.io/gorm"

type Product struct {
	ID    uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	Name  string  `gorm:"type:varchar(100);not null" json:"name"`
	Price float64 `gorm:"not null" json:"price"`  
	Image string  `gorm:"type:text;not null" json:"image"`
	Description string  `gorm:"type:text" json:"description"`
}

func MigrateProduct(db *gorm.DB) error {
	return db.AutoMigrate(&Product{})
}
