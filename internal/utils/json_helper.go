package utils

import (
	"encoding/json"
	"net/http"

	"github.com/shifat0/pharmacy-management/internal/validator"
)

type JSONHelper struct{}
type APIResponse struct {
	Success bool        `json:"success"`
	Status  int         `json:"status"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func NewJSONHelper() *JSONHelper {
	return &JSONHelper{}
}

func (j *JSONHelper) DecodeRequest(r *http.Request, dest interface{}) error {
	return json.NewDecoder(r.Body).Decode(dest)
}

func Response(w http.ResponseWriter, statusCode int, success bool, data interface{}, errMsg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := APIResponse{
		Success: success,
		Status:  statusCode,
		Data:    data,
		Error:   errMsg,
	}

	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

func (j *JSONHelper) WriteResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	Response(w, statusCode, true, data, "")
}

func (j *JSONHelper) WriteError(w http.ResponseWriter, statusCode int, message string) {
	Response(w, statusCode, false, nil, message)
}

func (h *JSONHelper) WriteValidationError(w http.ResponseWriter, errs validator.ValidationErrors) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error":  "Validation failed",
		"fields": errs,
	})
}
