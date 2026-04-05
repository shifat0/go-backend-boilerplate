package validator

import (
	"fmt"
	"strings"
)

// ValidationError represents a single validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationErrors is a collection of validation errors
type ValidationErrors []ValidationError

func (v ValidationErrors) Error() string {
	var msgs []string
	for _, err := range v {
		msgs = append(msgs, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(msgs, "; ")
}

// Validator interface that all request validators must implement
type Validator interface {
	Validate() ValidationErrors
}

// Helper function to check if validation passed
func IsValid(v Validator) (bool, ValidationErrors) {
	errs := v.Validate()
	return len(errs) == 0, errs
}
