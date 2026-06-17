package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"ardoise/internal/db"
)

func (h *Handler) UpdatePrinterSettings(w http.ResponseWriter, r *http.Request) {
	paperWidth, err := strconv.Atoi(r.FormValue("paper_width"))
	if err != nil {
		http.Error(w, "invalid paper_width", http.StatusBadRequest)
		return
	}

	var chars int
	switch paperWidth {
	case 58:
		chars = 32
	case 80:
		chars = 48
	default:
		http.Error(w, "paper_width must be 58 or 80", http.StatusBadRequest)
		return
	}

	roundScale, err := strconv.Atoi(r.FormValue("round_scale"))
	if err != nil || (roundScale != 1 && roundScale != 2) {
		roundScale = 1
	}

	blankLines, err := strconv.Atoi(r.FormValue("blank_lines"))
	if err != nil || blankLines < 0 {
		blankLines = 0
	} else if blankLines > 10 {
		// Don't waste paper
		blankLines = 10
	}

	settings := db.PrinterSettings{
		IP:         r.FormValue("ip"),
		Port:       r.FormValue("port"),
		Chars:      chars,
		RoundScale: roundScale,
		BlankLines: blankLines,
	}

	if err := db.SavePrinterSettings(h.db, settings); err != nil {
		slog.Error("failed to save printer settings", "error", err)
		http.Error(w, "failed to save settings", http.StatusInternalServerError)
		return
	}

	if h.printer != nil {
		h.printer.UpdateConfig(settings.IP, settings.Port, settings.Chars, settings.RoundScale, settings.BlankLines)
	}

	slog.Info("printer settings updated",
		"ip", settings.IP, "port", settings.Port,
		"chars", settings.Chars, "round_scale", settings.RoundScale, "blank_lines", settings.BlankLines)

	w.WriteHeader(http.StatusNoContent)
}
