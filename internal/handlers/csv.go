package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"ardoise/internal/db"
)

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", `attachment; filename="ardoise-items.csv"`)
	if err := db.ExportItems(h.db, w); err != nil {
		slog.Error("failed to export items", "error", err)
	}
}

func (h *Handler) ImportCSV(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	file, _, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "failed to read uploaded file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	imported, skipped, warned, err := db.ImportItems(h.db, file)
	if err != nil {
		slog.Error("csv import failed", "error", err)
		http.Error(w, "import failed: "+err.Error(), http.StatusBadRequest)
		return
	}

	slog.Info("csv import complete", "imported", imported, "skipped", skipped, "warned", warned)
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"imported":%d,"skipped":%d,"warned":%d}`, imported, skipped, warned)
}
