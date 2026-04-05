package pharmacy

import "github.com/shifat0/pharmacy-management/internal/validator"

// CreatePharmacyRequest represents the request to create a pharmacy
type CreatePharmacyRequest struct {
	Name      string `json:"name"`
	CreatedBy int64  `json:"created_by"`
}

// Validate implements the Validator interface
func (r CreatePharmacyRequest) Validate() validator.ValidationErrors {
	var errs validator.ValidationErrors

	// Validate name
	validator.Add(&errs, validator.Required(r.Name, "name"))
	if r.Name != "" {
		validator.Add(&errs, validator.MinLength(r.Name, "name", 3))
		validator.Add(&errs, validator.MaxLength(r.Name, "name", 100))
	}

	// Validate created_by
	validator.Add(&errs, validator.GreaterThan(r.CreatedBy, "created_by", 0))

	return errs
}

// UpdatePharmacyRequest represents the request to update a pharmacy
type UpdatePharmacyRequest struct {
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active,omitempty"`
}

// Validate implements the Validator interface
func (r UpdatePharmacyRequest) Validate() validator.ValidationErrors {
	var errs validator.ValidationErrors

	// Validate name (optional, but if provided must be valid)
	if r.Name != "" {
		validator.Add(&errs, validator.MinLength(r.Name, "name", 3))
		validator.Add(&errs, validator.MaxLength(r.Name, "name", 100))
	}

	return errs
}

// GetPharmaciesQuery represents query parameters for getting pharmacies
type GetPharmaciesQuery struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Status   string `json:"status"`
}

// Validate implements the Validator interface
func (r GetPharmaciesQuery) Validate() validator.ValidationErrors {
	var errs validator.ValidationErrors

	// Validate page
	if r.Page < 1 {
		validator.Add(&errs, &validator.ValidationError{
			Field:   "page",
			Message: "must be at least 1",
		})
	}

	// Validate page_size
	if r.PageSize < 1 {
		validator.Add(&errs, &validator.ValidationError{
			Field:   "page_size",
			Message: "must be at least 1",
		})
	}
	validator.Add(&errs, validator.Max(int64(r.PageSize), "page_size", 100))

	// Validate status
	if r.Status != "" {
		validator.Add(&errs, validator.OneOf(r.Status, "status", []string{"active", "inactive", "all"}))
	}

	return errs
}

type deletePharmacyRequest struct {
	Reason string `json:"reason"`
}

func (r deletePharmacyRequest) Validate() validator.ValidationErrors {
	var errs validator.ValidationErrors

	// Validate reason
	validator.Add(&errs, validator.Required(r.Reason, "reason"))
	validator.Add(&errs, validator.MinLength(r.Reason, "reason", 3))
	validator.Add(&errs, validator.MaxLength(r.Reason, "reason", 200))

	return errs
}
