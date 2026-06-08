package models

import "gorm.io/gorm"

// User merepresentasikan pengguna aplikasi (mirip model User di Laravel).
type User struct {
	gorm.Model        // ID, CreatedAt, UpdatedAt, DeletedAt
	Name       string `gorm:"type:varchar(255);not null"`
	Email      string `gorm:"type:varchar(255);uniqueIndex;not null"`
	Password   string `gorm:"type:varchar(255);not null"` // disimpan sebagai hash bcrypt
}
