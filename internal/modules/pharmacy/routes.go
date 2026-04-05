package pharmacy

import (
	"log/slog"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/shifat0/pharmacy-management/internal/utils"
)

type Handler struct {
	service *Service
	json    *utils.JSONHelper
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{
		service: service,
		json:    utils.NewJSONHelper(),
		logger:  logger,
	}
}

func RegisterRoutes(mux *http.ServeMux, db *sqlx.DB, logger *slog.Logger) {
	r := NewRepository(db, logger)
	s := NewService(r, logger)
	h := NewHandler(s, logger)

	mux.Handle("POST /pharmacies", http.HandlerFunc(h.createPharmacy))
	mux.Handle("GET /pharmacies", http.HandlerFunc(h.getPharmaciesHandler))
	mux.Handle("GET /pharmacies/{id}", http.HandlerFunc(h.getPharmacyByIDHandler))
	mux.Handle("PATCH /pharmacies/{id}", http.HandlerFunc(h.updatePharmacyHandler))
	mux.Handle("DELETE /pharmacies/{id}", http.HandlerFunc(h.deletePharmacyHandler))
}
