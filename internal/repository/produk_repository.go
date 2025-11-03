package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type ProdukRepository struct {
	Repository[entity.Produk]
}

func NewProdukRepository(db *gorm.DB) *ProdukRepository {
	return &ProdukRepository{
		Repository: Repository[entity.Produk]{
			DB: db,
		},
	}
}

func (r *ProdukRepository) FindByTokoId(entities *[]entity.Produk, tokoId uint) error {
	return r.DB.Where("id_toko = ?", tokoId).Find(entities).Error
}

func (r *ProdukRepository) FindByIdAndTokoId(entity *entity.Produk, id, tokoId uint) error {
	return r.DB.Where("id = ? AND id_toko = ?", id, tokoId).First(entity).Error
}

func (r *ProdukRepository) FindWithPagination(entities *[]entity.Produk, limit, offset int, namaProduk *string, categoryId *uint, tokoId *uint, maxHarga, minHarga *int64) error {
	query := r.DB
	if namaProduk != nil && *namaProduk != "" {
		query = query.Where("nama_produk LIKE ?", "%"+*namaProduk+"%")
	}
	if categoryId != nil {
		query = query.Where("id_category = ?", *categoryId)
	}
	if tokoId != nil {
		query = query.Where("id_toko = ?", *tokoId)
	}
	if maxHarga != nil {
		query = query.Where("harga_reseller <= ?", *maxHarga)
	}
	if minHarga != nil {
		query = query.Where("harga_reseller >= ?", *minHarga)
	}
	return query.Limit(limit).Offset(offset).Find(entities).Error
}

func (r *ProdukRepository) FindBySlug(entity *entity.Produk, slug string) error {
	return r.DB.Where("slug = ?", slug).First(entity).Error
}





