package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/Keindra271111/ecommerce/internal/config"
	"github.com/Keindra271111/ecommerce/internal/repository"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using default values")
	}

	cfg := config.Load()

	fmt.Println("=== Configuration Loaded ===")
	fmt.Println("DB Host:", cfg.DBHost)
	fmt.Println("DB User:", cfg.DBUser)
	fmt.Println("DB Name:", cfg.DBName)
	fmt.Println("Server Port:", cfg.Port)

	db := repository.ConnectDB(cfg)
	defer db.Close()

	fmt.Println("Database connection is ready!")
}