package entity

type FotoProduk struct {
	ID       uint   `gorm:"column:id;primaryKey;not null;autoIncrement"`
	IdProduk uint   `gorm:"column:id_produk;not null"`
	Url      string `gorm:"column:url;not null"`
}

func (FotoProduk) TableName() string {
	return "foto_produk"
}
