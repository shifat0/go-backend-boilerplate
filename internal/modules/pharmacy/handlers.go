package pharmacy

import (
	"net/http"
	"strconv"

	"github.com/shifat0/pharmacy-management/internal/validator"
)

func (h *Handler) createPharmacy(w http.ResponseWriter, r *http.Request) {
	var req CreatePharmacyRequest

	if err := h.json.DecodeRequest(r, &req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate request
	if valid, errs := validator.IsValid(req); !valid {
		h.logger.Error("Validation failed", "errors", errs)
		h.json.WriteValidationError(w, errs)
		return
	}

	p := &Pharmacy{
		Name:      req.Name,
		CreatedBy: req.CreatedBy,
	}

	if err := h.service.CreatePharmacy(r.Context(), p); err != nil {
		h.logger.Error("Failed to create pharmacy", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Failed to create pharmacy: "+err.Error())
		return
	}

	h.json.WriteResponse(w, http.StatusCreated, p)
}

func (h *Handler) getPharmaciesHandler(w http.ResponseWriter, r *http.Request) {
	pharmacies, err := h.service.GetAllPharmacies(r.Context())

	if err != nil {
		h.logger.Error("Failed to get pharmacies", "error", err)
		h.json.WriteError(w, http.StatusInternalServerError, "Failed to retrieve pharmacies")
		return
	}

	h.json.WriteResponse(w, http.StatusOK, pharmacies)
}

func (h *Handler) getPharmacyByIDHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid pharmacy ID", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid pharmacy ID")
		return
	}

	pharmacy, err := h.service.GetPharmacyByID(r.Context(), id)
	if err != nil {
		h.logger.Error("Failed to retrieve pharmacy", "error", err)
		h.json.WriteError(w, http.StatusInternalServerError, "Failed to retrieve pharmacy")
		return
	}

	if pharmacy == nil {
		h.json.WriteError(w, http.StatusNotFound, "Pharmacy not found")
		return
	}

	h.json.WriteResponse(w, http.StatusOK, pharmacy)
}

func (h *Handler) updatePharmacyHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid pharmacy ID", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid pharmacy ID")
		return
	}

	var req UpdatePharmacyRequest
	if err := h.json.DecodeRequest(r, &req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate request
	if valid, errs := validator.IsValid(req); !valid {
		h.json.WriteValidationError(w, errs)
		return
	}

	p := &Pharmacy{
		ID:       id,
		Name:     req.Name,
		IsActive: req.IsActive,
	}

	err = h.service.UpdatePharmacy(r.Context(), p)

	if err != nil {
		h.logger.Error("Failed to update pharmacy", "error", err)
		h.json.WriteError(w, http.StatusInternalServerError, "Failed to update pharmacy:"+" "+err.Error())
		return
	}

	h.json.WriteResponse(w, http.StatusOK, p)
}

func (h *Handler) deletePharmacyHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Error("Invalid pharmacy ID", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid pharmacy ID")
		return
	}

	var req deletePharmacyRequest
	if err := h.json.DecodeRequest(r, &req); err != nil {
		h.logger.Error("Failed to decode request", "error", err)
		h.json.WriteError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	if valid, errs := validator.IsValid(req); !valid {
		h.json.WriteValidationError(w, errs)
		return
	}

	err = h.service.DeletePharmacy(r.Context(), id, req.Reason)
	if err != nil {
		h.logger.Error("Failed to delete pharmacy", "error", err)
		h.json.WriteError(w, http.StatusInternalServerError, "Failed to delete pharmacy:"+" "+err.Error())
		return
	}

	h.json.WriteResponse(w, http.StatusOK, map[string]string{
		"message": "Pharmacy deleted successfully",
	})
}
