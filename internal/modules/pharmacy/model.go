package pharmacy

import "time"

// Pharmacy represents a pharmacy in the system
type Pharmacy struct {
	ID           int64     `json:"id" db:"id"`
	CreatedBy    int64     `json:"created_by" db:"created_by"`
	Name         string    `json:"name" db:"name"`
	IsActive     *bool     `json:"is_active" db:"is_active"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	IsDeleted    bool      `json:"is_deleted" db:"is_deleted"`
	DeleteReason *string   `json:"delete_reason,omitempty" db:"delete_reason"`
}
