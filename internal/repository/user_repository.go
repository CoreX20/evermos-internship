package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type UserRepository struct {
	Repository[entity.User]
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		Repository: Repository[entity.User]{
			DB: db,
		},
	}
}

func (r *UserRepository) FindByPhone(entity *entity.User, phone string) error {
	return r.DB.Where("no_telp = ?", phone).First(entity).Error
}

func (r *UserRepository) FindByEmail(entity *entity.User, email string) error {
	return r.DB.Where("email = ?", email).First(entity).Error
}