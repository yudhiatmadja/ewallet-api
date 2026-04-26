package domain

import (
	"time"
)

type Wallet struct {
	ID uint `gorm:"primaryKey"`
	UserID uint `gorm:"not null"`
	Balance float64 `gorm:"type:decimal(10,2);not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}