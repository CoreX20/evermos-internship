package entity

import "time"

type Category struct {
	ID           uint      `gorm:"column:id;primaryKey;not null;autoIncrement"`
	NamaCategory string    `gorm:"column:nama_category;not null"`
	CreatedAt    time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Category) TableName() string {
	return "category"
}





