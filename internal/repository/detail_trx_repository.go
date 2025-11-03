package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type DetailTrxRepository struct {
	Repository[entity.DetailTrx]
}

func NewDetailTrxRepository(db *gorm.DB) *DetailTrxRepository {
	return &DetailTrxRepository{
		Repository: Repository[entity.DetailTrx]{
			DB: db,
		},
	}
}

func (r *DetailTrxRepository) FindByTrxId(entities *[]entity.DetailTrx, trxId uint) error {
	return r.DB.Where("id_trx = ?", trxId).Find(entities).Error
}





