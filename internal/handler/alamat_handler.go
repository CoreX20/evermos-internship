package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type AlamatHandler struct {
	UseCase *usecase.AlamatUseCase
}

func NewAlamatHandler(useCase *usecase.AlamatUseCase) *AlamatHandler {
	return &AlamatHandler{
		UseCase: useCase,
	}
}

func (h *AlamatHandler) GetMyAlamat(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	judulAlamat := ctx.Query("judul_alamat")
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	response, err := h.UseCase.GetAlamatByUserId(userID, judulAlamat)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[[]model.AlamatResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    &response,
	})
}

func (h *AlamatHandler) GetAlamatById(ctx *fiber.Ctx) error {
	alamatIDStr := ctx.Params("id")
	alamatID, err := strconv.ParseUint(alamatIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid alamat ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetAlamatById(uint(alamatID))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.AlamatResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *AlamatHandler) CreateAlamat(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	request := new(model.CreateAlamatRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.JudulAlamat == "" || request.NamaPenerima == "" || request.NoTelp == "" || request.DetailAlamat == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Semua field wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	response, err := h.UseCase.CreateAlamat(userID, request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to POST data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[model.AlamatResponse]{
		Status:  true,
		Message: "Succeed to POST data",
		Data:    response,
	})
}

func (h *AlamatHandler) UpdateAlamat(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	alamatIDStr := ctx.Params("id")
	alamatID, err := strconv.ParseUint(alamatIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid alamat ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	request := new(model.UpdateAlamatRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	response, err := h.UseCase.UpdateAlamat(userID, uint(alamatID), request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to UPDATE data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.AlamatResponse]{
		Status:  true,
		Message: "Succeed to UPDATE data",
		Data:    response,
	})
}

func (h *AlamatHandler) DeleteAlamat(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	alamatIDStr := ctx.Params("id")
	alamatID, err := strconv.ParseUint(alamatIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid alamat ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	err = h.UseCase.DeleteAlamat(userID, uint(alamatID))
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





