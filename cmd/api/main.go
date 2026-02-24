package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/AlexG-SYS/lab4_alexguerra/internal/routes"
	_ "github.com/lib/pq"
)

func main() {
	// Reading DSN from .envrc environment variable
	dsn := os.Getenv("ECOMMERCE_DB_DSN")

	if dsn == "" {
		log.Fatal("ECOMMERCE_DB_DSN environment variable is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	srv := &http.Server{
		Addr:    ":4000",
		Handler: routes.SetupRoutes(db),
	}

	log.Printf("Starting server on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
