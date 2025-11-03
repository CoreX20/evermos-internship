package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type CategoryHandler struct {
	UseCase *usecase.CategoryUseCase
}

func NewCategoryHandler(useCase *usecase.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{
		UseCase: useCase,
	}
}

func (h *CategoryHandler) GetCategoryList(ctx *fiber.Ctx) error {
	response, err := h.UseCase.GetCategoryList()
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[[]model.CategoryResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}

func (h *CategoryHandler) GetCategoryById(ctx *fiber.Ctx) error {
	categoryIDStr := ctx.Params("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid category ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetCategoryById(uint(categoryID))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr("No Data Category"),
		})
	}

	return ctx.JSON(model.WebResponse[model.CategoryResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *CategoryHandler) CreateCategory(ctx *fiber.Ctx) error {
	request := new(model.CreateCategoryRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.NamaCategory == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Nama kategori wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	response, err := h.UseCase.CreateCategory(request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to POST data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[model.CategoryResponse]{
		Status:  true,
		Message: "Succeed to POST data",
		Data:    response,
	})
}

func (h *CategoryHandler) UpdateCategory(ctx *fiber.Ctx) error {
	categoryIDStr := ctx.Params("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid category ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	request := new(model.UpdateCategoryRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.NamaCategory == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Nama kategori wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	response, err := h.UseCase.UpdateCategory(uint(categoryID), request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to UPDATE data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.CategoryResponse]{
		Status:  true,
		Message: "Succeed to UPDATE data",
		Data:    response,
	})
}

func (h *CategoryHandler) DeleteCategory(ctx *fiber.Ctx) error {
	categoryIDStr := ctx.Params("id")
	categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid category ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	err = h.UseCase.DeleteCategory(uint(categoryID))
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to DELETE data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[string]{
		Status:  true,
		Message: "Succeed to DELETE data",
		Data:    utils.StringPtr(""),
	})
}





