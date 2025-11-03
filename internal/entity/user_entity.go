package entity

import "time"

type User struct {
	ID   uint   `gorm:"column:id;primaryKey;not null;autoIncrement"`
	Nama string `gorm:"column:nama;not null"`
	KataSandi string `gorm:"column:kata_sandi;not null"`
	NoTelp string `gorm:"column:no_telp;not null;unique"`
	TanggalLahir time.Time `gorm:"column:tanggal_lahir"`
	JenisKelamin string `gorm:"column:jenis_kelamin;type:enum('Laki-laki,Perempuan');default:'Laki-laki'"`
	Tentang string `gorm:"column:tentang;type:text"`
	Pekerjaan string `gorm:"column:pekerjaan"`
	Email string `gorm:"column:email;not null;unique"`
	IdProvinsi string `gorm:"column:id_provinsi"`
	IdKota string `gorm:"column:id_kota"`
	IsAdmin bool `gorm:"column:isAdmin"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime"`
}
func(User) TableName() string {
	return "users"
}