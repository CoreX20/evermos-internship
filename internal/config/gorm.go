package config

import (
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func InitDB(cfg *Config) (*gorm.DB, error) {
	db, err := gorm.Open(mysql.Open(cfg.DBDSN), &gorm.Config{})

	if err != nil {
		log.Fatal("failed to connect database : ", err)
	} else {
		fmt.Println("Database connected successfully")
	}

	connection, err := db.DB()
	if err != nil {
		log.Fatal("failed to connect database : ", err)
	} 

	connection.SetMaxIdleConns(cfg.DBMaxIdleConns)
	connection.SetMaxOpenConns(cfg.DBMaxOpenConns)
	connection.SetConnMaxLifetime(cfg.DBMaxLifetime)

	return db, nil
}



