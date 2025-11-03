package config

import (
	"os"
	"time"
)

type Config struct{
	AppPort string
	DBDSN string
	JWTSecret string
	UploadPath string
	DBMaxIdleConns int
	DBMaxOpenConns int
	DBMaxLifetime time.Duration
}

func LoadConfig() *Config {
	return &Config{
		AppPort: os.Getenv("APP_PORT"),
		DBDSN: os.Getenv("DB_DSN"),
		JWTSecret: os.Getenv("JWT_SECRET"),
		UploadPath: os.Getenv("UPLOAD_PATH"),
		DBMaxIdleConns: 10,
		DBMaxOpenConns: 100,
		DBMaxLifetime: time.Hour,
	}
}