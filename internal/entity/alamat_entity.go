package entity

import "time"

type Alamat struct {
	ID           uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	IdUser       uint      `gorm:"column:id_user;not null"`
	JudulAlamat  string    `gorm:"column:judul_alamat;not null"`
	NamaPenerima string    `gorm:"column:nama_penerima;not null"`
	NoTelp       string    `gorm:"column:no_telp;not null"`
	DetailAlamat string    `gorm:"column:detail_alamat;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Alamat) TableName() string {
	return "alamat"
}





