package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type TrxHandler struct {
    UseCase *usecase.TrxUseCase
}

func NewTrxHandler(useCase *usecase.TrxUseCase) *TrxHandler {
    return &TrxHandler{UseCase: useCase}
}

func (h *TrxHandler) CreateTrx(ctx *fiber.Ctx) error {
    userID, ok := ctx.Locals("user_id").(uint)
    if !ok {
        return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Unauthorized",
            Errors:  utils.StringPtr("User ID not found"),
        })
    }

    req := new(model.CreateTrxRequest)
    if err := ctx.BodyParser(req); err != nil {
        return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Invalid body",
            Errors:  utils.StringPtr(err.Error()),
        })
    }

    res, err := h.UseCase.CreateTrx(userID, req)
    if err != nil {
        return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Failed to POST data",
            Errors:  utils.StringPtr(err.Error()),
        })
    }

    return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[model.TrxResponse]{
        Status:  true,
        Message: "Succeed to POST data",
        Data:    res,
    })
}

func (h *TrxHandler) GetMyTrx(ctx *fiber.Ctx) error {
    userID, ok := ctx.Locals("user_id").(uint)
    if !ok {
        return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Unauthorized",
            Errors:  utils.StringPtr("User ID not found"),
        })
    }

    res, err := h.UseCase.GetMyTrx(userID)
    if err != nil {
        return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Failed to GET transaksi",
            Errors:  utils.StringPtr(err.Error()),
        })
    }

    return ctx.JSON(model.WebResponse[model.TrxListResponse]{
        Status:  true,
        Message: "Succeed to GET transaksi",
        Data:    res,
    })
}

func (h *TrxHandler) GetMyTrxById(ctx *fiber.Ctx) error {
    userID, ok := ctx.Locals("user_id").(uint)
    if !ok {
        return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Unauthorized",
            Errors:  utils.StringPtr("User ID not found"),
        })
    }

    idStr := ctx.Params("id")
    id, err := strconv.ParseUint(idStr, 10, 32)
    if err != nil {
        return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Invalid transaksi ID",
            Errors:  utils.StringPtr("Bad Request"),
        })
    }

    res, err := h.UseCase.GetMyTrxById(userID, uint(id))
    if err != nil {
        return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
            Status:  false,
            Message: "Failed to GET data",
            Errors:  utils.StringPtr(err.Error()),
        })
    }

    return ctx.JSON(model.WebResponse[model.TrxResponse]{
        Status:  true,
        Message: "Succeed to GET data",
        Data:    res,
    })
}


