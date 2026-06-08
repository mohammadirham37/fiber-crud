package models

import "gorm.io/gorm"

type JenisProduk struct {
	gorm.Model           // Otomatis menambahkan ID, CreatedAt, UpdatedAt, DeletedAt
	Nama       string    `gorm:"type:varchar(255);not null"`
	Deskripsi  string    `gorm:"type:text"`
	Products   []Product // Satu jenis punya banyak produk (mirip hasMany di Laravel)
}
