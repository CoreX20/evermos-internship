package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TokoHandler struct {
	UseCase *usecase.TokoUseCase
}

func NewTokoHandler(useCase *usecase.TokoUseCase) *TokoHandler {
	return &TokoHandler{
		UseCase: useCase,
	}
}

func (h *TokoHandler) GetMyToko(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	response, err := h.UseCase.GetTokoByUserId(userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Gagal mendapatkan toko",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.TokoResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *TokoHandler) GetTokoById(ctx *fiber.Ctx) error {
	tokoIDStr := ctx.Params("id_toko")
	tokoID, err := strconv.ParseUint(tokoIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid toko ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetTokoById(uint(tokoID))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr("Toko tidak ditemukan"),
		})
	}

	return ctx.JSON(model.WebResponse[model.TokoResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *TokoHandler) GetAllToko(ctx *fiber.Ctx) error {
	request := &model.TokoListRequest{}
	request.Limit = 10
	request.Page = 1

	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			request.Limit = limit
		}
	}

	if pageStr := ctx.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil {
			request.Page = page
		}
	}
	
	request.Nama = ctx.Query("nama", "")

	response, err := h.UseCase.GetAllToko(request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.TokoListResponse]{
		Status: true,
		Message: "Succeed to GET data",
		Data: response,
	})
}

func (h *TokoHandler) UpdateToko(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	tokoIDStr := ctx.Params("id_toko")
	tokoID, err := strconv.ParseUint(tokoIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid toko ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	request := new(model.UpdateTokoRequest)

	if namaToko := ctx.FormValue("nama_toko"); namaToko != "" {
		request.NamaToko = namaToko
	}

	if photoFile, err := ctx.FormFile("photo"); err == nil && photoFile != nil {
		savedPath, err := utils.SaveUploadedFile(ctx, "photo", h.UseCase.UploadPath)
		if err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
				Status:  false,
				Message: "Failed to upload photo",
				Errors:  utils.StringPtr(err.Error()),
			})
		}
		request.UrlFoto = savedPath
	}

	if request.NamaToko == "" && request.UrlFoto == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Minimal salah satu field harus diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

 	_, err2 := h.UseCase.UpdateToko(userID, uint(tokoID), request)
	if err2 != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to UPDATE data",
			Errors:  utils.StringPtr(err2.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[string]{
		Status:  true,
		Message: "Succeed to UPDATE data",
		Data:    utils.StringPtr("Update toko succeed"),
	})
}

