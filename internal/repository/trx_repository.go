package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type TrxRepository struct {
	Repository[entity.Trx]
}

func NewTrxRepository(db *gorm.DB) *TrxRepository {
	return &TrxRepository{
		Repository: Repository[entity.Trx]{
			DB: db,
		},
	}
}

func (r *TrxRepository) FindByUserId(entities *[]entity.Trx, userId uint) error {
	return r.DB.Where("id_user = ?", userId).Order("created_at DESC").Find(entities).Error
}

func (r *TrxRepository) FindByIdAndUserId(entity *entity.Trx, id, userId uint) error {
	return r.DB.Where("id = ? AND id_user = ?", id, userId).First(entity).Error
}

func (r *TrxRepository) FindByKodeInvoice(entity *entity.Trx, kodeInvoice string) error {
	return r.DB.Where("kode_invoice = ?", kodeInvoice).First(entity).Error
}





