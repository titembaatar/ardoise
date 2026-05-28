package main

import (
	"log"
	"net/http"

	"ardoise/internal/db"
	"ardoise/internal/config"
	"ardoise/internal/handlers"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}

	defer database.Close()
	log.Println("database opened successfully")

	mux := http.NewServeMux()
	h := handlers.New(database)
	h.RegisterRoutes(mux)
	log.Printf("ardoise listening on port: %s", cfg.Port)
	http.ListenAndServe(":"+cfg.Port, mux)
}
