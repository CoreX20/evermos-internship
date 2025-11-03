package model

import "mime/multipart"

type ProdukResponse struct {
	ID            uint                 `json:"id"`
	NamaProduk    string               `json:"nama_produk"`
	Slug          string               `json:"slug"`
	HargaReseller int64             `json:"harga_reseller"`
	HargaKonsumen int64               `json:"harga_konsumen"`
	Stok          int                  `json:"stok"`
	Deskripsi     string               `json:"deskripsi"`
	Toko          TokoResponse  		`json:"toko"`
	Category      CategoryResponse     `json:"category"`       
	Photos        []FotoProdukResponse `json:"photos"`
}

type ProdukListItem struct {
	ID            uint                 `json:"id"`
	NamaProduk    string               `json:"nama_produk"`
	Slug          string               `json:"slug"`
	HargaReseller int64             `json:"harga_reseller"`
	HargaKonsumen int64               `json:"harga_konsumen"`
	Stok          int                  `json:"stok"`
	Deskripsi     string               `json:"deskripsi"`
	IdToko        uint                 `json:"id_toko"`       
	IdCategory    uint                 `json:"id_category"`  
	FotoProduk    []FotoProdukResponse `json:"foto_produk"`   
}

type FotoProdukResponse struct {
	ID       uint   `json:"id"`
	IdProduk uint   `json:"product_id"`
	Url      string `json:"url"`
}

type CreateProdukRequest struct {
	NamaProduk    string                  `form:"nama_produk"`
	HargaReseller string                  `form:"harga_reseller"`
	HargaKonsumen string                  `form:"harga_konsumen"`
	Stok          int                     `form:"stok"`
	Deskripsi     string                  `form:"deskripsi"`
	CategoryID    uint                    `form:"category_id"`
	Photo         []*multipart.FileHeader `form:"photos"`
}

type UpdateProdukRequest struct {
	NamaProduk    string `form:"nama_produk"`
	HargaReseller string `form:"harga_reseller"`
	HargaKonsumen string `form:"harga_konsumen"`
	Stok          int    `form:"stok"`
	Deskripsi     string `form:"deskripsi"`
	CategoryId    uint   `form:"category_id"`
	Photos        []*multipart.FileHeader `form:"photos"`
}

type ProdukListRequest struct {
	Limit      int     `query:"limit"`
	NamaProduk *string `query:"nama_produk"`
	Page       int     `query:"page"`
	CategoryID *uint   `query:"category_id"`
	TokoID     *uint   `query:"toko_id"`
	MinHarga   *int64  `query:"min_harga"`
	MaxHarga   *int64  `query:"max_harga"`
}

type ProdukListResponse struct {
	Data       []ProdukListItem `json:"data"`
	Page       int              `json:"page"`
	Limit      int              `json:"limit"`
}
