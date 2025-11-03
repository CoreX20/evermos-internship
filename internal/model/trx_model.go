package model

import "time"

type CreateTrxItem struct {
    ProdukID  uint `json:"product_id"`
    Kuantitas int  `json:"kuantitas"`
}

type CreateTrxRequest struct {
    AlamatKirim      uint           `json:"alamat_kirim"`
    MethodBayar      string         `json:"method_bayar"`
    DetailTrx        []CreateTrxItem `json:"detail_trx"`
}

type TrxDetailItemResponse struct {
    LogProdukID uint   `json:"log_produk_id"`
    NamaProduk  string `json:"nama_produk"`
    Slug        string `json:"slug"`
    Kuantitas   int    `json:"kuantitas"`
    HargaSatuan int    `json:"harga_satuan"`
    HargaTotal  int    `json:"harga_total"`
}

type TrxResponse struct {
    ID          uint                     `json:"id"`
    KodeInvoice string                   `json:"kode_invoice"`
    HargaTotal  int                      `json:"harga_total"`
    MethodBayar string                   `json:"method_bayar"`
    CreatedAt   time.Time                `json:"created_at"`
    Items       []TrxDetailItemResponse  `json:"items"`
}

type TrxListItem struct {
    ID          uint      `json:"id"`
    KodeInvoice string    `json:"kode_invoice"`
    HargaTotal  int       `json:"harga_total"`
    CreatedAt   time.Time `json:"created_at"`
}

type TrxListResponse struct {
    Data []TrxListItem `json:"data"`
}


