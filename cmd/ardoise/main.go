package main

import (
	"log/slog"
	"net/http"
	"os"

	"ardoise/internal/backup"
	"ardoise/internal/config"
	"ardoise/internal/db"
	"ardoise/internal/handlers"
	"ardoise/internal/logger"
	"ardoise/internal/printer"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("failed to load config: " + err.Error())
	}

	_, cleanup, err := logger.Init(cfg.LogLevel, cfg.LogFile)
	if err != nil {
		panic("failed to init logger: " + err.Error())
	}
	defer cleanup()

	if cfg.AdminPassword == "" {
		slog.Warn("admin password not set. Admin is unprotected")
	}

	database, err := db.Open(cfg.DBPath)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer database.Close()
	slog.Info("database opened successfully")

	if cfg.Backup {
		backup.Start(database, cfg.BackupDir, cfg.BackupInterval, cfg.BackupKeep)
	} else {
		slog.Info("backup disabled")
	}

	printerDefaults := db.PrinterSettings{
		IP:         cfg.PrinterIP,
		Port:       cfg.PrinterPort,
		Chars:      cfg.PrinterChars,
		RoundScale: cfg.PrinterRoundScale,
		BlankLines: cfg.PrinterBlankLines,
	}
	printerSettings := db.GetPrinterSettings(database, printerDefaults)

	if printerSettings.IP == "" {
		slog.Warn("printer IP not set")
	}

	mux := http.NewServeMux()
	p := printer.New(
		printerSettings.IP,
		printerSettings.Port,
		cfg.BarName,
		printerSettings.Chars,
		printerSettings.RoundScale,
		printerSettings.BlankLines,
	)
	if err := handlers.InitTemplates(); err != nil {
		slog.Error("failed to init templates", "error", err)
		os.Exit(1)
	}

	h := handlers.New(database, p, cfg.BarName, cfg.AdminPassword, printerDefaults)
	h.RegisterRoutes(mux)

	mux.Handle(
		"GET /static/",
		http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))),
	)

	slog.Info("ardoise listening", "port", cfg.Port)
	loggedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Debug("request", "method", r.Method, "path", r.URL.Path)
		mux.ServeHTTP(w, r)
	})

	if err := http.ListenAndServe(":"+cfg.Port, loggedMux); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}
}
