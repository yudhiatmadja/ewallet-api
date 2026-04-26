package service

import (
	"errors"
	"ewallet-api/internal/domain"
	"ewallet-api/internal/repository"
	

	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Name string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type UserService interface {
	RegisterUser(input RegisterInput) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) RegisterUser(input RegisterInput) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	user := domain.User{
		Name: input.Name,
		Email: input.Email,
		Password: string(hashedPassword),
	}
	return s.repo.CreateUserWithWallet(&user)
}