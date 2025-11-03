package config

import (
	"rakamin-internship/internal/delivery/http/middleware"
	"rakamin-internship/internal/delivery/http/route"
	"rakamin-internship/internal/handler"
	"rakamin-internship/internal/repository"
	"rakamin-internship/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB      *gorm.DB
	App     *fiber.App
	JWTSecret string
}

func Bootstrap(config *BootstrapConfig, cfg *Config) {
	// setup repositories
	userRepository := repository.NewUserRepository(config.DB)
	tokoRepository := repository.NewTokoRepository(config.DB)
	alamatRepository := repository.NewAlamatRepository(config.DB)
	categoryRepository := repository.NewCategoryRepository(config.DB)
	produkRepository := repository.NewProdukRepository(config.DB)
	fotoProdukRepository := repository.NewFotoProdukRepository(config.DB)
	trxRepository := repository.NewTrxRepository(config.DB)
	detailTrxRepository := repository.NewDetailTrxRepository(config.DB)
	logProdukRepository := repository.NewLogProdukRepository(config.DB)

	// setup use cases
	provCityUseCase := usecase.NewProvinceCityUseCase("https://www.emsifa.com/api-wilayah-indonesia/api")
	userUseCase := usecase.NewUserUseCase(userRepository, tokoRepository, provCityUseCase, config.JWTSecret, config.DB)
	tokoUseCase := usecase.NewTokoUseCase(tokoRepository, userRepository, cfg.UploadPath)	
	alamatUseCase := usecase.NewAlamatUseCase(alamatRepository)
	categoryUseCase := usecase.NewCategoryUseCase(categoryRepository)
	produkUseCase := usecase.NewProdukUseCase(produkRepository, fotoProdukRepository, tokoRepository, categoryRepository, cfg.UploadPath)
	trxUseCase := usecase.NewTrxUseCase(trxRepository, detailTrxRepository, logProdukRepository, produkRepository, config.DB)

	// setup handler
	provCityHandler := handler.NewProvinceCityHandler(provCityUseCase)
	authHandler := handler.NewAuthHandler(userUseCase)
	userHandler := handler.NewUserHandler(userUseCase)
	tokoHandler := handler.NewTokoHandler(tokoUseCase)
	alamatHandler := handler.NewAlamatHandler(alamatUseCase)
	categoryHandler := handler.NewCategoryHandler(categoryUseCase)
	produkHandler := handler.NewProdukHandler(produkUseCase)
	trxHandler := handler.NewTrxHandler(trxUseCase)

	// setup middleware
	authMiddleware := middleware.AuthMiddleware(config.JWTSecret)
	adminMiddleware := middleware.AdminMiddleware()

	routeConfig := route.RouteConfig{
		App:                 config.App,
		ProvinceCityHandler: provCityHandler,
		AuthHandler:         authHandler,
		UserHandler:         userHandler,
		TokoHandler:         tokoHandler,
		AlamatHandler:       alamatHandler,
		CategoryHandler:     categoryHandler,
		ProdukHandler:       produkHandler,
		TrxHandler:          trxHandler,
		AuthMiddleware:      authMiddleware,
		AdminMiddleware:     adminMiddleware,
	}

	routeConfig.Setup()
}