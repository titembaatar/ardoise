package main

import (
	"log"
	"net/http"

	"ardoise/internal/config"
	"ardoise/internal/db"
	"ardoise/internal/handlers"
	"ardoise/internal/printer"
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
	p := printer.New(cfg.PrinterIP, cfg.PrinterPort, cfg.BarName)
	if err := handlers.InitTemplates(); err != nil {
		log.Fatalf("failed to init templates: %v", err)
	}

	h := handlers.New(database, p, cfg.BarName, cfg.AdminPassword)
	h.RegisterRoutes(mux)

	mux.Handle("GET /static/",
		http.StripPrefix("/static/",
			http.FileServer(http.Dir("web/static")),
		),
	)
	loggedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		mux.ServeHTTP(w, r)
	})

	log.Printf("ardoise listening on port: %s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, loggedMux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
