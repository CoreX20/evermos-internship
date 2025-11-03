package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
)

type TokoUseCase struct {
	TokoRepository *repository.TokoRepository
	UserRepository *repository.UserRepository
	UploadPath string
}

func NewTokoUseCase(tokoRepo *repository.TokoRepository, userRepo *repository.UserRepository, uploadPath string) *TokoUseCase {
	return &TokoUseCase{
		TokoRepository: tokoRepo,
		UserRepository: userRepo,
		UploadPath: uploadPath,
	}
}

func (c *TokoUseCase) GetAllToko(request *model.TokoListRequest) (*model.TokoListResponse, error){
	limit := request.Limit
	if limit <= 0 {
		limit = 10
	}

	page := request.Page
	if page <= 0 {
		page = 1
	}

	offset := (page - 1) * limit
	
	var tokoList []entity.Toko
	if err := c.TokoRepository.FindWithPagination(&tokoList, limit, offset, request.Nama); err != nil {
		return nil, fmt.Errorf("failed to get toko: %w", err)
	}

	response := make([]model.TokoResponse, len(tokoList))
	for i, toko := range tokoList {
		response[i] = model.TokoResponse{
			ID:toko.ID,
			NamaToko: toko.NamaToko,
			UrlFoto: toko.UrlFoto,
			IdUser: toko.IdUser,
		}
	}
	return &model.TokoListResponse{
		Page:page,
		Limit: limit,
		Data: response,
	}, nil
}

func (c *TokoUseCase) GetTokoByUserId(userID uint) (*model.TokoResponse, error) {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindByUserId(toko, userID); err != nil {
		return nil, errors.New(err.Error())
	}

	response := &model.TokoResponse{
		ID:       toko.ID,
		NamaToko: toko.NamaToko,
		UrlFoto:  toko.UrlFoto,
		IdUser:   toko.IdUser,
	}

	return response, nil
}

func (c *TokoUseCase) GetTokoById(id uint) (*model.TokoResponse, error) {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindById(toko, id); err != nil {
		return nil, errors.New(err.Error())
	}

	response := &model.TokoResponse{
		ID:       toko.ID,
		IdUser:   toko.IdUser,
		NamaToko: toko.NamaToko,
		UrlFoto:  toko.UrlFoto,
	}

	return response, nil
}

func (c *TokoUseCase) UpdateToko(userID, tokoID uint, request *model.UpdateTokoRequest) (*model.TokoResponse, error) {
	toko := new(entity.Toko)
	if err := c.TokoRepository.FindByIdAndUserId(toko, tokoID, userID); err != nil {
		return nil, errors.New(err.Error())
	}

	if toko.IdUser != userID {
		return nil, errors.New("anda tidak memiliki akses untuk mengupdate toko ini")
	}

	if request.NamaToko != "" {
		toko.NamaToko = request.NamaToko
	}
	if request.UrlFoto != "" {
		toko.UrlFoto = request.UrlFoto
	}

	if err := c.TokoRepository.Update(toko); err != nil {
		return nil, fmt.Errorf("failed to update toko: %w", err)
	}

	response := &model.TokoResponse{
		ID:       toko.ID,
		IdUser:   toko.IdUser,
		NamaToko: toko.NamaToko,
		UrlFoto:  toko.UrlFoto,
	}

	return response, nil
}

