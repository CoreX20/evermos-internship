package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type FotoProdukRepository struct {
	Repository[entity.FotoProduk]
}

func NewFotoProdukRepository(db *gorm.DB) *FotoProdukRepository {
	return &FotoProdukRepository{
		Repository: Repository[entity.FotoProduk]{
			DB: db,
		},
	}
}

func (r *FotoProdukRepository) FindByProdukId(entities *[]entity.FotoProduk, produkId uint) error {
	return r.DB.Where("id_produk = ?", produkId).Find(entities).Error
}

func (r *FotoProdukRepository) DeleteByProdukId(produkId uint) error {
	return r.DB.Where("id_produk = ?", produkId).Delete(&entity.FotoProduk{}).Error
}





