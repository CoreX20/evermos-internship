package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
	"rakamin-internship/internal/utils"
	"strconv"
)

type ProdukUseCase struct {
	ProdukRepository     *repository.ProdukRepository
	FotoProdukRepository *repository.FotoProdukRepository
	TokoRepository       *repository.TokoRepository
	CategoryRepository   *repository.CategoryRepository
	UploadPath           string
}

func NewProdukUseCase(
	produkRepo *repository.ProdukRepository,
	fotoProdukRepo *repository.FotoProdukRepository,
	tokoRepo *repository.TokoRepository,
	categoryRepo *repository.CategoryRepository,
	uploadPath string,
) *ProdukUseCase {
	return &ProdukUseCase{
		ProdukRepository:     produkRepo,
		FotoProdukRepository: fotoProdukRepo,
		TokoRepository:       tokoRepo,
		CategoryRepository:   categoryRepo,
		UploadPath:           uploadPath,
	}
}

func (c *ProdukUseCase) GetProdukList(request *model.ProdukListRequest) (*model.ProdukListResponse, error) {
	limit := request.Limit
	if limit <= 0 {
		limit = 10
	}

	page := request.Page
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit

	var produkList []entity.Produk
	if err := c.ProdukRepository.FindWithPagination(&produkList, limit, offset, request.NamaProduk, request.CategoryID, request.TokoID, request.MaxHarga, request.MinHarga); err != nil {
		return nil, fmt.Errorf("failed to get produk: %w", err)
	}

	response := make([]model.ProdukListItem, len(produkList))
	for i, produk := range produkList {
		var fotoList []entity.FotoProduk
		c.FotoProdukRepository.FindByProdukId(&fotoList, produk.ID)
		
		fotoResponse := make([]model.FotoProdukResponse, len(fotoList))
		for j, foto := range fotoList {
			fotoResponse[j] = model.FotoProdukResponse{
				ID:       foto.ID,
				IdProduk: foto.IdProduk,
				Url:      foto.Url,
			}
		}

		hargaReseller, _ := strconv.ParseInt(produk.HargaReseller, 10, 64)
		hargaKonsumen, _ := strconv.ParseInt(produk.HargaKonsumen, 10, 64)

		response[i] = model.ProdukListItem{
			ID:            produk.ID,
			NamaProduk:    produk.NamaProduk,
			Slug:          produk.Slug,
			HargaReseller: hargaReseller,
			HargaKonsumen: hargaKonsumen,
			Stok:          produk.Stok,
			Deskripsi:     produk.Deskripsi,
			IdToko:        produk.IdToko,
			IdCategory:    produk.IdCategory,
			FotoProduk:    fotoResponse,
		}
	}

	return &model.ProdukListResponse{
		Data:       response,
		Page:       page,
		Limit:      limit,
	}, nil
}

func (c *ProdukUseCase) GetProdukById(id uint) (*model.ProdukResponse, error) {
	produk := new(entity.Produk)
	if err := c.ProdukRepository.FindById(produk, id); err != nil {
		return nil, errors.New("no data product")
	}

	toko := new(entity.Toko)
	if err := c.TokoRepository.FindById(toko, produk.IdToko); err != nil {
		return nil, errors.New("no data toko")
	}

	category := new(entity.Category)
	if err := c.CategoryRepository.FindById(category, produk.IdCategory); err != nil {
		return nil, errors.New("no data category")
	}

	var fotoList []entity.FotoProduk
	c.FotoProdukRepository.FindByProdukId(&fotoList, produk.ID)
	
	fotoResponse := make([]model.FotoProdukResponse, len(fotoList))
	for i, foto := range fotoList {
		fotoResponse[i] = model.FotoProdukResponse{
			ID:       foto.ID,
			IdProduk: foto.IdProduk,
			Url:      foto.Url,
		}
	}

	hargaReseller, _ := strconv.ParseInt(produk.HargaReseller, 10, 64)
	hargaKonsumen, _ := strconv.ParseInt(produk.HargaKonsumen, 10, 64)

	response := model.ProdukResponse{
		ID:            produk.ID,
		NamaProduk:    produk.NamaProduk,
		Slug:          produk.Slug,
		HargaReseller: hargaReseller,
		HargaKonsumen: hargaKonsumen,
		Stok:          produk.Stok,
		Deskripsi:     produk.Deskripsi,
		Toko: model.TokoResponse{
			ID:       toko.ID,
			NamaToko: toko.NamaToko,
			UrlFoto:  toko.UrlFoto,
		},
		Category: model.CategoryResponse{
			ID:           category.ID,
			NamaCategory: category.NamaCategory,
		},
		Photos: fotoResponse,
	}

	return &response, nil
}

func (c *ProdukUseCase) CreateProduk(userID uint, request *model.CreateProdukRequest, fotoUrls []string) (*model.ProdukResponse, error) {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindByUserId(toko, userID); err != nil {
		return nil, errors.New(err.Error())
	}

	category := new(entity.Category)
	if err := c.CategoryRepository.FindById(category, request.CategoryID); err != nil {
		return nil, errors.New(err.Error())
	}

	slug := utils.GenerateSlug(request.NamaProduk)
	
	baseSlug := slug
	counter := 1
	for {
		existing := new(entity.Produk)
		if err := c.ProdukRepository.FindBySlug(existing, slug); err != nil {
			break 
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
		counter++
	}

	produk := &entity.Produk{
		NamaProduk:    request.NamaProduk,
		Slug:          slug,
		HargaReseller: request.HargaReseller,
		HargaKonsumen: request.HargaKonsumen,
		Stok:          request.Stok,
		Deskripsi:     request.Deskripsi,
		IdToko:        toko.ID,
		IdCategory:    request.CategoryID,
	}

	if err := c.ProdukRepository.Create(produk); err != nil {
		return nil, fmt.Errorf("failed to create produk: %w", err)
	}

	for _, url := range fotoUrls {
		fotoProduk := &entity.FotoProduk{
			IdProduk: produk.ID,
			Url:      url,
		}
		if err := c.FotoProdukRepository.Create(fotoProduk); err != nil {
			c.ProdukRepository.Delete(produk)
			return nil, fmt.Errorf("failed to create foto produk: %w", err)
		}
	}

	return c.GetProdukById(produk.ID)
}

func (c *ProdukUseCase) UpdateProduk(userID, produkID uint, request *model.UpdateProdukRequest, fotoUrls []string) (*model.ProdukResponse, error) {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindByUserId(toko, userID); err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	produk := new(entity.Produk)
	if err := c.ProdukRepository.FindByIdAndTokoId(produk, produkID, toko.ID); err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	if request.NamaProduk != "" {
		produk.NamaProduk = request.NamaProduk
		produk.Slug = utils.GenerateSlug(request.NamaProduk)
	}
	if request.HargaReseller != "" {
		produk.HargaReseller = request.HargaReseller
	}
	if request.HargaKonsumen != "" {
		produk.HargaKonsumen = request.HargaKonsumen
	}
	if request.Stok >= 0 {
		produk.Stok = request.Stok
	}
	if request.Deskripsi != "" {
		produk.Deskripsi = request.Deskripsi
	}
	if request.CategoryId > 0 {
		category := new(entity.Category)
		if err := c.CategoryRepository.FindById(category, request.CategoryId); err != nil {
			return nil, errors.New("kategori tidak ditemukan")
		}
		produk.IdCategory = request.CategoryId
	}

	if err := c.ProdukRepository.Update(produk); err != nil {
		return nil, fmt.Errorf("failed to update produk: %w", err)
	}
	
	if len(fotoUrls) > 0 {
        if err := c.FotoProdukRepository.DeleteByProdukId(produkID); err != nil {
            return nil, fmt.Errorf("failed to delete old photos: %w", err)
        }

        for _, url := range fotoUrls {
            fotoProduk := &entity.FotoProduk{
                IdProduk: produk.ID,
                Url:      url,
            }
            if err := c.FotoProdukRepository.Create(fotoProduk); err != nil {
                return nil, fmt.Errorf("failed to create foto produk: %w", err)
            }
        }
    }

	return c.GetProdukById(produk.ID)
}

func (c *ProdukUseCase) DeleteProduk(userID, produkID uint) error {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindByUserId(toko, userID); err != nil {
		return errors.New("toko tidak ditemukan")
	}

	produk := new(entity.Produk)
	if err := c.ProdukRepository.FindByIdAndTokoId(produk, produkID, toko.ID); err != nil {
		return errors.New(err.Error())
	}

	if err := c.FotoProdukRepository.DeleteByProdukId(produkID); err != nil {
		return fmt.Errorf("failed to delete foto produk: %w", err)
	}

	if err := c.ProdukRepository.Delete(produk); err != nil {
		return fmt.Errorf("failed to delete produk: %w", err)
	}

	return nil
}
