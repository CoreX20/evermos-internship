package usecase

import (
	"errors"
	"fmt"
	"rakamin-internship/internal/entity"
	"rakamin-internship/internal/model"
	"rakamin-internship/internal/repository"
	"rakamin-internship/internal/utils"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserUseCase struct {
	UserRepository *repository.UserRepository
	TokoRepository *repository.TokoRepository
	ProvinceCityUseCase *ProvinceCityUseCase
	JWTSecret      string
	DB *gorm.DB
}

func NewUserUseCase(userRepo *repository.UserRepository, tokoRepo *repository.TokoRepository, provinceCityUseCase *ProvinceCityUseCase, jwtSecret string, db *gorm.DB) *UserUseCase {
	return &UserUseCase{
		UserRepository: userRepo,
		TokoRepository: tokoRepo,
		JWTSecret:      jwtSecret,
		ProvinceCityUseCase: provinceCityUseCase,
		DB: db,
	}
}

func (c *UserUseCase) Register(request *model.RegisterUserRequest) (*model.RegisterUserResponse, error) {
	existingUser := new(entity.User)
	if err := c.UserRepository.FindByEmail(existingUser, request.Email); err == nil {
		return nil, errors.New("email sudah terdaftar")
	}

	if err := c.UserRepository.FindByPhone(existingUser, request.NoTelp); err == nil {
		return nil, errors.New("nomor telepon sudah terdaftar")
	}

	tx := c.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.KataSandi), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	tanggalLahir, err := time.Parse("02/01/2006", request.TanggalLahir)
	if err != nil {
		return nil, errors.New("format tanggal lahir tidak valid, gunakan format DD-MM-YYYY")
	}

	user := &entity.User{
		Nama:         request.Nama,
		KataSandi:    string(hashedPassword),
		NoTelp:       request.NoTelp,
		TanggalLahir: tanggalLahir,
		Pekerjaan:    request.Pekerjaan,
		Email:        request.Email,
		IdProvinsi:   request.IdProvinsi,
		IdKota:       request.IdKota,
		IsAdmin:      false,
	}

	if err := tx.Create(user).Error; err != nil {
		tx.Rollback()
		return nil, errors.New(err.Error())
	}

	toko := &entity.Toko{
		IdUser:  user.ID,
		NamaToko: fmt.Sprintf("Toko %s", user.Nama),
		UrlFoto: "",
	}

	if err := tx.Create(toko).Error; err != nil {
		tx.Rollback()
		return nil, errors.New(err.Error())
	}

	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		return nil, errors.New(err.Error())
	}

	response := &model.RegisterUserResponse{
		Nama: user.Nama,
		Email: user.Email,
		NoTelp: user.NoTelp,
	}

	return response, nil
}

func (c *UserUseCase) Login(request *model.LoginUserRequest) (*model.LoginUserResponse, error) {
	user := new(entity.User)
	
	if err := c.UserRepository.FindByPhone(user, request.NoTelp); err != nil {
		return nil, errors.New("no telp atau kata sandi salah")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(request.KataSandi)); err != nil {
		return nil, errors.New("nomor telepon atau kata sandi salah")
	}

	token, err := utils.GenerateJWT(user.ID, user.Email, user.IsAdmin, c.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	var provinceData *model.ProvinceDataResponse
	if user.IdProvinsi != "" {
		provinceReq := &model.ProvinceDetailRequest{ProvinceID: user.IdProvinsi}
		if data, err := c.ProvinceCityUseCase.GetDetailProvince(provinceReq); err == nil {
			provinceData = data
		} else {
			return nil, fmt.Errorf("failed to get province data: %w", err)
		}
	}

	var cityData *model.CityDataResponse
	if user.IdKota != "" {
		cityReq := &model.CityDetailRequest{CityID: user.IdKota}
		if data, err := c.ProvinceCityUseCase.GetDetailCity(cityReq); err == nil {
			cityData = data
		} else {
			return nil, fmt.Errorf("failed to get city data: %w", err)
		}
	}

	response := &model.LoginUserResponse{
		Nama:         user.Nama,
		NoTelp:       user.NoTelp,
		TanggalLahir: user.TanggalLahir.Format("02/01/2006"),
		Tentang:      user.Tentang,
		Pekerjaan:    user.Pekerjaan,
		Email:        user.Email,
		IdProvinsi:   *provinceData,
		IdKota:       *cityData,
		Token:        token,
	}

	return response, nil
}

func (c *UserUseCase) GetProfile(userID uint) (*model.GetProfileResponse, error) {
	user := new(entity.User)
	if err := c.UserRepository.FindById(user, userID); err != nil {
		return nil, errors.New(err.Error())
	}

	response := &model.GetProfileResponse{
		ID:           user.ID,
		Nama:         user.Nama,
		NoTelp:       user.NoTelp,
		TanggalLahir: user.TanggalLahir.Format("02/01/2006"),
		JenisKelamin: user.JenisKelamin,
		Tentang:      user.Tentang,
		Pekerjaan:    user.Pekerjaan,
		Email:        user.Email,
		IdProvinsi:   user.IdProvinsi,
		IdKota:       user.IdKota,
		IsAdmin:      user.IsAdmin,
	}

	return response, nil
}

func (c *UserUseCase) UpdateProfile(userID uint, request *model.UpdateProfileRequest) (*model.GetProfileResponse, error) {
	user := new(entity.User)
	if err := c.UserRepository.FindById(user, userID); err != nil {
		return nil, errors.New("user tidak ditemukan")
	}

	if request.Email != "" && request.Email != user.Email {
		existingUser := new(entity.User)
		if err := c.UserRepository.FindByEmail(existingUser, request.Email); err == nil {
			return nil, errors.New("email sudah terdaftar")
		}
		user.Email = request.Email
	}

	if request.Nama != "" {
		user.Nama = request.Nama
	}
	if request.TanggalLahir != "" {
		tanggalLahir, err := time.Parse("02/01/2006", request.TanggalLahir)
		if err != nil {
			return nil, errors.New("format tanggal lahir tidak valid, gunakan format YYYY-MM-DD")
		}
		user.TanggalLahir = tanggalLahir
	}
	if request.JenisKelamin != "" {
		user.JenisKelamin = request.JenisKelamin
	}
	if request.Tentang != "" {
		user.Tentang = request.Tentang
	}
	if request.Pekerjaan != "" {
		user.Pekerjaan = request.Pekerjaan
	}
	if request.IdProvinsi != "" {
		user.IdProvinsi = request.IdProvinsi
	}
	if request.IdKota != "" {
		user.IdKota = request.IdKota
	}

	if err := c.UserRepository.Update(user); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	response := &model.GetProfileResponse{
		ID:           user.ID,
		Nama:         user.Nama,
		NoTelp:       user.NoTelp,
		TanggalLahir: user.TanggalLahir.Format("02/01/2006"),
		JenisKelamin: user.JenisKelamin,
		Tentang:      user.Tentang,
		Pekerjaan:    user.Pekerjaan,
		Email:        user.Email,
		IdProvinsi:   user.IdProvinsi,
		IdKota:       user.IdKota,
		IsAdmin:      user.IsAdmin,
	}

	return response, nil
}

func (c *UserUseCase) UpdatePassword(userID uint, request *model.UpdatePasswordRequest) error {
	user := new(entity.User)
	if err := c.UserRepository.FindById(user, userID); err != nil {
		return errors.New("user tidak ditemukan")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.KataSandi), []byte(request.KataSandiLama)); err != nil {
		return errors.New("kata sandi lama salah")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.KataSandiBaru), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	user.KataSandi = string(hashedPassword)

	if err := c.UserRepository.Update(user); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}

	return nil
}