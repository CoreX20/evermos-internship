package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type ProvinceCityHandler struct {
	UseCase *usecase.ProvinceCityUseCase
}

func NewProvinceCityHandler(useCase *usecase.ProvinceCityUseCase) *ProvinceCityHandler {
	return &ProvinceCityHandler{
		UseCase: useCase,
	}
}

func (h *ProvinceCityHandler) GetListProvince(ctx *fiber.Ctx) error {
	request := new(model.ProvinceListRequest)
	request.Limit = 10
	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			request.Limit = limit
		}
	}

	request.Search = ctx.Query("search", "")

	request.Page = 1
	if pageStr := ctx.Query("page"); pageStr !="" {
		if page,err := strconv.Atoi(pageStr); err == nil && page >0 {
			request.Page = page
		}
	}

	response,err := h.UseCase.GetListProvinces(request)
	if len(response) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "No provinces found ",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to get cities",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[[]model.ProvinceDataResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}

func (h *ProvinceCityHandler) GetListCity(ctx *fiber.Ctx) error {
	request := &model.CityListRequest{
		ProvinceID: ctx.Params("prov_id"),
	}
	if request.ProvinceID == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Province ID is required",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetListCity(request)

	if len(response) == 0 {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "No cities found ",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to get cities",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[[]model.CityDataResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}



func (h *ProvinceCityHandler) GetDetailProvince(c *fiber.Ctx) error {
	request := &model.ProvinceDetailRequest{
		ProvinceID: c.Params("prov_id"),
	}

	if request.ProvinceID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Province ID is required",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetDetailProvince(request)

	if response == nil {
		return c.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "No detail province found",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Province not found",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return c.JSON(model.WebResponse[*model.ProvinceDataResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}

func (h *ProvinceCityHandler) GetDetailCity(c *fiber.Ctx) error {
	request := &model.CityDetailRequest{
		CityID: c.Params("city_id"),
	}

	if request.CityID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "City ID is required",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetDetailCity(request)
	
	if response == nil {
		return c.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "No cities found for this province",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "City not found",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return c.JSON(model.WebResponse[*model.CityDataResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}