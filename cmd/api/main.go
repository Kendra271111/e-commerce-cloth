package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Keindra271111/ecommerce/internal/config"
	"github.com/Keindra271111/ecommerce/internal/handlers"
	"github.com/Keindra271111/ecommerce/internal/repository"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	cfg := config.Load()

	db := repository.ConnectDB(cfg)
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	productHandler := handlers.NewProductHandler(productRepo)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/products", productHandler.GetAll)
	mux.HandleFunc("GET /api/products/{id}", productHandler.GetByID)
	mux.HandleFunc("POST /api/products", productHandler.Create)
	mux.HandleFunc("PUT /api/products/{id}", productHandler.Update)
	mux.HandleFunc("DELETE /api/products/{id}", productHandler.Delete)

	fmt.Println("Server running on http://localhost:" + cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
