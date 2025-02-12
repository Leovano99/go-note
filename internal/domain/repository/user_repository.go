package repository

import "go-note/internal/domain/entity"

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *entity.User) error
	FindByEmail(email string) (*entity.User, error)
	FindByID(id string) (*entity.User, error)
}

