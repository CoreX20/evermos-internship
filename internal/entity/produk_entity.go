package entity

import "time"

type Produk struct {
	ID            uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	NamaProduk    string    `gorm:"column:nama_produk;not null"`
	Slug          string    `gorm:"column:slug;not null"`
	HargaReseller string    `gorm:"column:harga_reseller;not null"`
	HargaKonsumen string    `gorm:"column:harga_konsumen;not null"`
	Stok          int       `gorm:"column:stok;not null;default:0"`
	Deskripsi     string    `gorm:"column:deskripsi;type:text"`
	IdToko        uint      `gorm:"column:id_toko;not null"`
	IdCategory    uint      `gorm:"column:id_category;not null"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Produk) TableName() string {
	return "produk"
}





