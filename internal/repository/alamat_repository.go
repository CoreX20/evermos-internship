package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type AlamatRepository struct {
	Repository[entity.Alamat]
}

func NewAlamatRepository(db *gorm.DB) *AlamatRepository {
	return &AlamatRepository{
		Repository: Repository[entity.Alamat]{
			DB: db,
		},
	}
}

func (r *AlamatRepository) FindByUserId(entities *[]entity.Alamat, userId uint, judulAlamat string) error {
	query := r.DB.Where("id_user = ?", userId)
	if judulAlamat != "" {
		query = query.Where("judul_alamat LIKE ?", "%"+judulAlamat+"%")
	}
	return query.Find(entities).Error
}

func (r *AlamatRepository) FindByIdAndUserId(entity *entity.Alamat, id, userId uint) error {
	return r.DB.Where("id = ? AND id_user = ?", id, userId).First(entity).Error
}





