package model

type CategoryResponse struct {
	ID           uint   `json:"id"`
	NamaCategory string `json:"nama_category"`
}

type CreateCategoryRequest struct {
	NamaCategory string `json:"nama_category"`
}

type UpdateCategoryRequest struct {
	NamaCategory string `json:"nama_category"`
}

type CategoryListRequest struct {
	Limit  int    `query:"limit"`
	Search string `query:"search"`
	Page   int    `query:"page"`
}
