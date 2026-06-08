package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model          // Otomatis menambahkan ID, CreatedAt, UpdatedAt, DeletedAt
	Name        string  `gorm:"type:varchar(255);not null"`
	Description string  `gorm:"type:text"`
	Price       float64 `gorm:"type:decimal(10,2);not null"`

	JenisProdukID uint        `gorm:"not null"` // Foreign key (mirip belongsTo di Laravel)
	JenisProduk   JenisProduk // Relasi untuk Preload nama jenis
}
