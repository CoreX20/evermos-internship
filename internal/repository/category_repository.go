package repository

import (
	"rakamin-internship/internal/entity"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	Repository[entity.Category]
}

func NewCategoryRepository(db *gorm.DB) *CategoryRepository {
	return &CategoryRepository{
		Repository: Repository[entity.Category]{
			DB: db,
		},
	}
}

func (r *CategoryRepository) FindWithPagination(entities *[]entity.Category, limit, offset int, search string) error {
	query := r.DB
	if search != "" {
		query = query.Where("nama_category LIKE ?", "%"+search+"%")
	}
	return query.Limit(limit).Offset(offset).Find(entities).Error
}

func (r *CategoryRepository) Count(search string) (int64, error) {
	var count int64
	query := r.DB.Model(&entity.Category{})
	if search != "" {
		query = query.Where("nama_category LIKE ?", "%"+search+"%")
	}
	err := query.Count(&count).Error
	return count, err
}





