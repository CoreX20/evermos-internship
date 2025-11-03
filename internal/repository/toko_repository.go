package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type TokoRepository struct {
	Repository[entity.Toko]
}

func NewTokoRepository(db *gorm.DB) *TokoRepository {
	return &TokoRepository{
		Repository: Repository[entity.Toko]{
			DB: db,
		},
	}
}

func (r *TokoRepository) FindByUserId(entity *entity.Toko, userId uint) error {
	return r.DB.Where("id_user = ?", userId).First(entity).Error
}

func (r *TokoRepository) FindByIdAndUserId(entity *entity.Toko, id, userId uint) error {
	return r.DB.Where("id = ? AND id_user = ?", id, userId).First(entity).Error
}

func (r *TokoRepository) FindWithPagination(entities *[]entity.Toko, limit, offset int, nama string) error {
	query := r.DB
	if nama != "" {
		query = query.Where("nama_toko LIKE ?", "%"+nama+"%")
	}
	return query.Limit(limit).Offset(offset).Find(entities).Error
}

