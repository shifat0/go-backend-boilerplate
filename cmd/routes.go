package cmd

import (
	"log/slog"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/shifat0/pharmacy-management/internal/modules/pharmacy"
)

func setupRoutes(db *sqlx.DB, logger *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("GET /health", healthHandler)

	// Register routes here
	pharmacy.RegisterRoutes(mux, db, logger)

	return mux
}
