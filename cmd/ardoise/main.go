package main

import (
	"log"
	"net/http"

	"ardoise/internal/db"
	"ardoise/internal/config"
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

	http.ListenAndServe(":"+cfg.Port, nil)
}
