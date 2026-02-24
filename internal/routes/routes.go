package routes

import (
	"net/http"

	"database/sql"

	"github.com/AlexG-SYS/lab4_alexguerra/internal/data"
	"github.com/AlexG-SYS/lab4_alexguerra/internal/handlers"
	"github.com/AlexG-SYS/lab4_alexguerra/internal/helpers"
)

func SetupRoutes(db *sql.DB) http.Handler {
	app := &helpers.Application{}
	h := &handlers.Handler{
		App:    app,
		Models: data.ProductModel{DB: db},
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", h.HomeHandler)
	mux.HandleFunc("/home", h.HomeHandler)
	mux.HandleFunc("/login", h.LoginHandler)
	mux.HandleFunc("POST /v1/products", h.CreateProductHandler)
	mux.HandleFunc("GET /v1/products/{id}", h.GetProductHandler)
	mux.HandleFunc("GET /v1/products", h.ListProductsHandler)
	mux.HandleFunc("PUT /v1/products/{id}", h.UpdateProductHandler)
	mux.HandleFunc("DELETE /v1/products/{id}", h.DeleteProductHandler)

	return mux
}
