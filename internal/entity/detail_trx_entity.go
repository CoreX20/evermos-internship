package entity

import "time"

type DetailTrx struct {
	ID          uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	IdTrx       uint      `gorm:"column:id_trx;not null"`
	IdLogProduk uint      `gorm:"column:id_log_produk;not null"`
	IdToko      uint      `gorm:"column:id_toko;not null"`
	Kuantitas   int       `gorm:"column:kuantitas;not null"`
	HargaTotal  int       `gorm:"column:harga_total;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (DetailTrx) TableName() string {
	return "detail_trx"
}





