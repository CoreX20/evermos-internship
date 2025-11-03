package route

import (
	"rakamin-internship/internal/handler"

	"github.com/gofiber/fiber/v2"
)

type RouteConfig struct {
	App                *fiber.App
	ProvinceCityHandler *handler.ProvinceCityHandler
	AuthHandler        *handler.AuthHandler
	UserHandler        *handler.UserHandler
	TokoHandler        *handler.TokoHandler
	AlamatHandler      *handler.AlamatHandler
	CategoryHandler    *handler.CategoryHandler
	ProdukHandler      *handler.ProdukHandler
    TrxHandler         *handler.TrxHandler
	AuthMiddleware     fiber.Handler
	AdminMiddleware    fiber.Handler
}

func (r *RouteConfig) Setup() {
	r.SetupGuestRoutes()
	r.SetupAuthRoutes()
}

func (r *RouteConfig) SetupGuestRoutes() {
	authGroup := r.App.Group("/auth")
	authGroup.Post("/register", r.AuthHandler.Register)
	authGroup.Post("/login", r.AuthHandler.Login)

	provCityGroup := r.App.Group("/provcity")
	provCityGroup.Get("/listprovincies", r.ProvinceCityHandler.GetListProvince)
	provCityGroup.Get("/listcities/:prov_id", r.ProvinceCityHandler.GetListCity)
	provCityGroup.Get("/detailprovince/:prov_id", r.ProvinceCityHandler.GetDetailProvince)
	provCityGroup.Get("/detailcity/:city_id", r.ProvinceCityHandler.GetDetailCity)
}

func (r *RouteConfig) SetupAuthRoutes() {
	r.App.Use(r.AuthMiddleware)

	//User route
	userGroup := r.App.Group("/user")
	userGroup.Get("/", r.UserHandler.GetProfile)
	userGroup.Put("/", r.UserHandler.UpdateProfile)
	userGroup.Put("/password", r.UserHandler.UpdatePassword)

	// Alamat route
	alamatGroup := userGroup.Group("/alamat", r.AuthMiddleware)
	alamatGroup.Get("/", r.AlamatHandler.GetMyAlamat)
	alamatGroup.Get("/:id", r.AlamatHandler.GetAlamatById)
	alamatGroup.Post("/", r.AlamatHandler.CreateAlamat)
	alamatGroup.Put("/:id", r.AlamatHandler.UpdateAlamat)
	alamatGroup.Delete("/:id", r.AlamatHandler.DeleteAlamat)

	// Toko route
	tokoGroup := r.App.Group("/toko", r.AuthMiddleware)
	tokoGroup.Get("/", r.TokoHandler.GetAllToko)
	tokoGroup.Get("/my", r.TokoHandler.GetMyToko)
	tokoGroup.Get("/:id_toko", r.TokoHandler.GetTokoById)
	tokoGroup.Put("/:id_toko", r.TokoHandler.UpdateToko)

	// Category routes
	categoryGroup := r.App.Group("/category")
	categoryGroup.Get("/", r.CategoryHandler.GetCategoryList)
	categoryGroup.Get("/:id", r.CategoryHandler.GetCategoryById)
	
	adminCategoryGroup := r.App.Group("/category", r.AdminMiddleware)
	adminCategoryGroup.Post("/", r.CategoryHandler.CreateCategory)
	adminCategoryGroup.Put("/:id", r.CategoryHandler.UpdateCategory)
	adminCategoryGroup.Delete("/:id", r.CategoryHandler.DeleteCategory)

	// Produk routes
	produkGroup := r.App.Group("/product")
	produkGroup.Get("/", r.ProdukHandler.GetProdukList)
	produkGroup.Get("/:id", r.ProdukHandler.GetProdukById)
	produkGroup.Post("/", r.ProdukHandler.CreateProduk)
	produkGroup.Put("/:id", r.ProdukHandler.UpdateProduk)
	produkGroup.Delete("/:id", r.ProdukHandler.DeleteProduk)

    // Transaksi routes
    trxGroup := r.App.Group("/trx")
    trxGroup.Get("/", r.TrxHandler.GetMyTrx)
    trxGroup.Get("/:id", r.TrxHandler.GetMyTrxById)
    trxGroup.Post("/", r.TrxHandler.CreateTrx)
}