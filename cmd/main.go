package main

import (
	"fmt"
	"log"
	"rakamin-internship/internal/config"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cfg := config.LoadConfig()
	
	db, err := config.InitDB(cfg)

	if err != nil {
		log.Fatalf("Error initializing database: %v", err)
    }

	fmt.Println("DB Connection established:", db)

	app := config.NewFiber()
	config.Bootstrap(&config.BootstrapConfig{
		DB:        db,
		App:       app,
		JWTSecret: cfg.JWTSecret,
	}, cfg)
	webPort := cfg.AppPort
	log.Printf("Server starting on port %s", webPort)
	app.Listen(fmt.Sprintf(":%s", webPort))
}