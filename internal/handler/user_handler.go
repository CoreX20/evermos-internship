package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	UseCase *usecase.UserUseCase
}

func NewUserHandler(useCase *usecase.UserUseCase) *UserHandler {
	return &UserHandler{
		UseCase: useCase,
	}
}

func (h *UserHandler) GetProfile(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	response, err := h.UseCase.GetProfile(userID)
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.GetProfileResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *UserHandler) UpdateProfile(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	request := new(model.UpdateProfileRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	response, err := h.UseCase.UpdateProfile(userID, request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to UPDATE data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.GetProfileResponse]{
		Status:  true,
		Message: "Succeed to UPDATE data",
		Data:    response,
	})
}

func (h *UserHandler) UpdatePassword(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	request := new(model.UpdatePasswordRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.KataSandiLama == "" || request.KataSandiBaru == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Kata sandi lama dan baru wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	err := h.UseCase.UpdatePassword(userID, request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Gagal mengupdate kata sandi",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[any]{
		Status:  true,
		Message: "Berhasil mengupdate kata sandi",
		Data:    nil,
	})
}





