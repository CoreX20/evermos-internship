package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
)

type AlamatUseCase struct {
	AlamatRepository *repository.AlamatRepository
}

func NewAlamatUseCase(alamatRepo *repository.AlamatRepository) *AlamatUseCase {
	return &AlamatUseCase{
		AlamatRepository: alamatRepo,
	}
}

func (c *AlamatUseCase) GetAlamatByUserId(userID uint, judulAlamat string) ([]model.AlamatResponse, error) {
	var alamatList []entity.Alamat
	if err := c.AlamatRepository.FindByUserId(&alamatList, userID, judulAlamat); err != nil {
		return nil, errors.New(err.Error())
	}

	response := make([]model.AlamatResponse, len(alamatList))
	for i, alamat := range alamatList {
		response[i] = model.AlamatResponse{
			ID:           alamat.ID,
			JudulAlamat:  alamat.JudulAlamat,
			NamaPenerima: alamat.NamaPenerima,
			NoTelp:       alamat.NoTelp,
			DetailAlamat: alamat.DetailAlamat,
		}
	}

	return response, nil
}

func (c *AlamatUseCase) GetAlamatById(id uint) (*model.AlamatResponse, error) {
	alamat := new(entity.Alamat)
	if err := c.AlamatRepository.FindById(alamat, id); err != nil {
		return nil, errors.New("alamat tidak ditemukan")
	}

	response := &model.AlamatResponse{
		ID:           alamat.ID,
		JudulAlamat:  alamat.JudulAlamat,
		NamaPenerima: alamat.NamaPenerima,
		NoTelp:       alamat.NoTelp,
		DetailAlamat: alamat.DetailAlamat,
	}

	return response, nil
}

func (c *AlamatUseCase) CreateAlamat(userID uint, request *model.CreateAlamatRequest) (*model.AlamatResponse, error) {
	alamat := &entity.Alamat{
		IdUser:       userID,
		JudulAlamat:  request.JudulAlamat,
		NamaPenerima: request.NamaPenerima,
		NoTelp:       request.NoTelp,
		DetailAlamat: request.DetailAlamat,
	}

	if err := c.AlamatRepository.Create(alamat); err != nil {
		return nil, fmt.Errorf("failed to create alamat: %w", err)
	}

	response := &model.AlamatResponse{
		ID:           alamat.ID,
		JudulAlamat:  alamat.JudulAlamat,
		NamaPenerima: alamat.NamaPenerima,
		NoTelp:       alamat.NoTelp,
		DetailAlamat: alamat.DetailAlamat,
	}

	return response, nil
}

func (c *AlamatUseCase) UpdateAlamat(userID, alamatID uint, request *model.UpdateAlamatRequest) (*model.AlamatResponse, error) {
	alamat := new(entity.Alamat)
	if err := c.AlamatRepository.FindByIdAndUserId(alamat, alamatID, userID); err != nil {
		return nil, errors.New(err.Error())
	}

	if request.NamaPenerima != "" {
		alamat.NamaPenerima = request.NamaPenerima
	}
	if request.NoTelp != "" {
		alamat.NoTelp = request.NoTelp
	}
	if request.DetailAlamat != "" {
		alamat.DetailAlamat = request.DetailAlamat
	}

	if err := c.AlamatRepository.Update(alamat); err != nil {
		return nil, fmt.Errorf("failed to update alamat: %w", err)
	}

	response := &model.AlamatResponse{
		ID:           alamat.ID,
		JudulAlamat:  alamat.JudulAlamat,
		NamaPenerima: alamat.NamaPenerima,
		NoTelp:       alamat.NoTelp,
		DetailAlamat: alamat.DetailAlamat,
	}

	return response, nil
}

func (c *AlamatUseCase) DeleteAlamat(userID, alamatID uint) error {
	alamat := new(entity.Alamat)
	if err := c.AlamatRepository.FindByIdAndUserId(alamat, alamatID, userID); err != nil {
		return errors.New(err.Error())
	}

	if err := c.AlamatRepository.Delete(alamat); err != nil {
		return fmt.Errorf("failed to delete alamat: %w", err)
	}

	return nil
}





