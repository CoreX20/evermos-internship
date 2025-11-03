package entity

import "time"

type Toko struct {
	ID      uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	IdUser  uint      `gorm:"column:id_user;not null"`
	NamaToko string   `gorm:"column:nama_toko;not null"`
	UrlFoto string    `gorm:"column:url_foto"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Toko) TableName() string {
	return "toko"
}





