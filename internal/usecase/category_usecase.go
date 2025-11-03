package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
)

type CategoryUseCase struct {
	CategoryRepository *repository.CategoryRepository
}

func NewCategoryUseCase(categoryRepo *repository.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{
		CategoryRepository: categoryRepo,
	}
}

func (c *CategoryUseCase) GetCategoryList() ([]model.CategoryResponse, error) {
	var categories []entity.Category
	if err := c.CategoryRepository.FindAll(&categories); err != nil {
		return nil, fmt.Errorf("failed to get categories: %w", err)
	}

	response := make([]model.CategoryResponse, len(categories))
	for i, category := range categories {
		response[i] = model.CategoryResponse{
			ID:           category.ID,
			NamaCategory: category.NamaCategory,
		}
	}
	return response, nil
}

func (c *CategoryUseCase) GetCategoryById(id uint) (*model.CategoryResponse, error) {
	category := new(entity.Category)
	if err := c.CategoryRepository.FindById(category, id); err != nil {
		return nil, errors.New("kategori tidak ditemukan")
	}

	response := model.CategoryResponse{
		ID:           category.ID,
		NamaCategory: category.NamaCategory,
	}

	return &response, nil
}

func (c *CategoryUseCase) CreateCategory(request *model.CreateCategoryRequest) (*model.CategoryResponse, error) {
	category := &entity.Category{
		NamaCategory: request.NamaCategory,
	}

	if err := c.CategoryRepository.Create(category); err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	response := model.CategoryResponse{
		ID:           category.ID,
		NamaCategory: category.NamaCategory,
	}

	return &response, nil
}

func (c *CategoryUseCase) UpdateCategory(id uint, request *model.UpdateCategoryRequest) (*model.CategoryResponse, error) {
	category := new(entity.Category)
	if err := c.CategoryRepository.FindById(category, id); err != nil {
		return nil, errors.New(err.Error())
	}

	if request.NamaCategory != "" {
		category.NamaCategory = request.NamaCategory
	}

	if err := c.CategoryRepository.Update(category); err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}

	response := model.CategoryResponse{
		ID:           category.ID,
		NamaCategory: category.NamaCategory,
	}

	return &response, nil
}

func (c *CategoryUseCase) DeleteCategory(id uint) error {
	category := new(entity.Category)
	if err := c.CategoryRepository.FindById(category, id); err != nil {
		return errors.New(err.Error())
	}

	if err := c.CategoryRepository.Delete(category); err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}

	return nil
}





