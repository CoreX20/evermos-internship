package entity

import "time"

type Trx struct {
	ID              uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	IdUser          uint      `gorm:"column:id_user;not null"`
	AlamatPengiriman uint    `gorm:"column:alamat_pengiriman;not null"`
	HargaTotal      int       `gorm:"column:harga_total;not null"`
	KodeInvoice     string    `gorm:"column:kode_invoice;not null;unique"`
	MethodBayar     string    `gorm:"column:method_bayar;not null"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Trx) TableName() string {
	return "trx"
}





