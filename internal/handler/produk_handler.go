package handler

import (
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/usecase"
	"rakamin-internship/internal/utils"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type ProdukHandler struct {
	UseCase *usecase.ProdukUseCase
}

func NewProdukHandler(useCase *usecase.ProdukUseCase) *ProdukHandler {
	return &ProdukHandler{
		UseCase: useCase,
	}
}

func (h *ProdukHandler) GetProdukList(ctx *fiber.Ctx) error {
	request := new(model.ProdukListRequest)
	request.Limit = 10
	if limitStr := ctx.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil && limit > 0 {
			request.Limit = limit
		}
	}

	if namaProduk := ctx.Query("nama_produk"); namaProduk != "" {
		request.NamaProduk = &namaProduk
	}

	if minHargaStr := ctx.Query("min_harga"); minHargaStr != "" {
		if minHarga, err := strconv.ParseInt(minHargaStr, 10, 64); err == nil {
			request.MinHarga = &minHarga
		}
	}

	if maxHargaStr := ctx.Query("max_harga"); maxHargaStr != "" {
		if maxHarga, err := strconv.ParseInt(maxHargaStr, 10, 64); err == nil {
			request.MaxHarga = &maxHarga
		}
	}

	request.Page = 1
	if pageStr := ctx.Query("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			request.Page = page
		}
	}

	if categoryIDStr := ctx.Query("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			id := uint(categoryID)
			request.CategoryID = &id
		}
	}

	if tokoIDStr := ctx.Query("toko_id"); tokoIDStr != "" {
		if tokoID, err := strconv.ParseUint(tokoIDStr, 10, 32); err == nil {
			id := uint(tokoID)
			request.TokoID = &id
		}
	}

	response, err := h.UseCase.GetProdukList(request)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.ProdukListResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *ProdukHandler) GetProdukById(ctx *fiber.Ctx) error {
	produkIDStr := ctx.Params("id")
	produkID, err := strconv.ParseUint(produkIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid produk ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	response, err := h.UseCase.GetProdukById(uint(produkID))
	if err != nil {
		return ctx.Status(fiber.StatusNotFound).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to GET data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.ProdukResponse]{
		Status:  true,
		Message: "Succeed to GET data",
		Data:    response,
	})
}

func (h *ProdukHandler) CreateProduk(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	request := new(model.CreateProdukRequest)
	request.NamaProduk = ctx.FormValue("nama_produk")
	request.HargaReseller = ctx.FormValue("harga_reseller")
	request.HargaKonsumen = ctx.FormValue("harga_konsumen")
	request.Deskripsi = ctx.FormValue("deskripsi")

	if categoryIDStr := ctx.FormValue("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			request.CategoryID = uint(categoryID)
		}
	}

	if stokStr := ctx.FormValue("stok"); stokStr != "" {
		if stok, err := strconv.Atoi(stokStr); err == nil {
			request.Stok = stok
		}
	}

	fotoUrls, err := utils.SaveUploadedFiles(ctx, "photos", h.UseCase.UploadPath)
	if err != nil {
		fotoUrls = []string{}
	}

	response, err := h.UseCase.CreateProduk(userID, request, fotoUrls)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to POST data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.Status(fiber.StatusCreated).JSON(model.WebResponse[model.ProdukResponse]{
		Status:  true,
		Message: "Succeed to POST data",
		Data:    response,
	})
}

func (h *ProdukHandler) UpdateProduk(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	produkIDStr := ctx.Params("id")
	produkID, err := strconv.ParseUint(produkIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid produk ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	request := new(model.UpdateProdukRequest)
	if namaProduk := ctx.FormValue("nama_produk"); namaProduk != "" {
		request.NamaProduk = namaProduk
	}
	if hargaReseller := ctx.FormValue("harga_reseller"); hargaReseller != "" {
		request.HargaReseller = hargaReseller
	}
	if hargaKonsumen := ctx.FormValue("harga_konsumen"); hargaKonsumen != "" {
		request.HargaKonsumen = hargaKonsumen
	}
	if deskripsi := ctx.FormValue("deskripsi"); deskripsi != "" {
		request.Deskripsi = deskripsi
	}
	
	if stokStr := ctx.FormValue("stok"); stokStr != "" {
		if stok, err := strconv.Atoi(stokStr); err == nil {
			request.Stok = stok
		}
	}
	if categoryIDStr := ctx.FormValue("category_id"); categoryIDStr != "" {
		if categoryID, err := strconv.ParseUint(categoryIDStr, 10, 32); err == nil {
			request.CategoryId = uint(categoryID)
		}
	}

	fotoUrls, err := utils.SaveUploadedFiles(ctx, "photos", h.UseCase.UploadPath)
	if err != nil {
		if !strings.Contains(err.Error(), "no files uploaded") {
			return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
				Status:  false,
				Message: "Failed to upload photos",
				Errors:  utils.StringPtr(err.Error()),
			})
		}
	}

	hasPhotos := len(fotoUrls) > 0
	hasTextUpdates := request.NamaProduk != "" || request.HargaReseller != "" || request.HargaKonsumen != "" || request.Deskripsi != "" || request.Stok != 0 || request.CategoryId != 0

	if !hasPhotos && !hasTextUpdates {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Minimal satu field harus diisi untuk update",
			Errors:  utils.StringPtr("Validation error"),
		})
	}

	response, err := h.UseCase.UpdateProduk(userID, uint(produkID), request, fotoUrls)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Failed to UPDATE data",
			Errors:  utils.StringPtr(err.Error()),
		})
	}

	return ctx.JSON(model.WebResponse[model.ProdukResponse]{
		Status:  true,
		Message: "Succeed to UPDATE data",
		Data:    response,
	})
}

func (h *ProdukHandler) DeleteProduk(ctx *fiber.Ctx) error {
	userID, ok := ctx.Locals("user_id").(uint)
	if !ok {
		return ctx.Status(fiber.StatusUnauthorized).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Unauthorized",
			Errors:  utils.StringPtr("User ID not found"),
		})
	}

	produkIDStr := ctx.Params("id")
	produkID, err := strconv.ParseUint(produkIDStr, 10, 32)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(model.WebResponse[any]{
			Status:  false,
			Message: "Invalid produk ID",
			Errors:  utils.StringPtr("Bad Request"),
		})
	}

	err = h.UseCase.DeleteProduk(userID, uint(produkID))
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

