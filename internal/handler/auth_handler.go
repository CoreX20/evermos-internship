package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	UseCase *usecase.UserUseCase
}

func NewAuthHandler(useCase *usecase.UserUseCase) *AuthHandler {
	return &AuthHandler{
		UseCase: useCase,
	}
}

func (h *AuthHandler) Register(ctx *fiber.Ctx) error {
	request := new(model.RegisterUserRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.Nama == "" || request.KataSandi == "" || request.NoTelp == "" || request.Email == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Nama, kata sandi, nomor telepon, dan email wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	_, err := h.UseCase.Register(request)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to POST data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[string]{
		Status:  true,
		Message: "Succeed to POST data",
		Data:    utils.StringPtr("Register Succeed"),
	})
}

func (h *AuthHandler) Login(ctx *fiber.Ctx) error {
	request := new(model.LoginUserRequest)
	if err := ctx.BodyParser(request); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid request body",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	if request.NoTelp == "" || request.KataSandi == "" {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Nomor telepon dan kata sandi wajib diisi",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	response, err := h.UseCase.Login(request)
	if err != nil {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to POST data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.LoginUserResponse]{
		Status:  true,
		Message: "Succeed to POST data",
		Data:    response,
	})
}

