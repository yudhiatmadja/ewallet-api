package repository

import (
	"ewallet-api/internal/domain"
	"gorm.io/gorm"
)

type UserRepository interface {
	CreateUserWithWallet(user *domain.User) error
}
type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}
func (r *userRepository) CreateUserWithWallet(user *domain.User) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}
		wallet := domain.Wallet{
			UserID:  user.ID,
			Balance: 0.00,
		}
		if err := tx.Create(&wallet).Error; err != nil {
			return err
		}
		return nil
	})
}
