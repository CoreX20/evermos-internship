package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type LogProdukRepository struct {
	Repository[entity.LogProduk]
}

func NewLogProdukRepository(db *gorm.DB) *LogProdukRepository {
	return &LogProdukRepository{
		Repository: Repository[entity.LogProduk]{
			DB: db,
		},
	}
}





