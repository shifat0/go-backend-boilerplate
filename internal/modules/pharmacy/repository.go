package pharmacy

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"github.com/jmoiron/sqlx"
)

type Repository struct {
	db     *sqlx.DB
	logger *slog.Logger
}

func NewRepository(db *sqlx.DB, logger *slog.Logger) *Repository {
	return &Repository{db: db, logger: logger}
}

// CreatePharmacy inserts a new pharmacy and returns the generated ID, timestamps, and is_active
func (r *Repository) CreatePharmacy(ctx context.Context, p *Pharmacy) error {
	var exists bool
	// check if user exists
	err := r.db.GetContext(ctx, &exists,
		`SELECT EXISTS (SELECT 1 FROM users WHERE id = $1)`,
		p.CreatedBy,
	)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("user not found")
	}

	query := `
		INSERT INTO pharmacies (name, created_by)
		VALUES ($1, $2)
		RETURNING id, created_at, updated_at, is_active
	`

	// use GetContext to scan directly into struct fields
	return r.db.GetContext(ctx, p, query, p.Name, p.CreatedBy)
}

// GetAllPharmacies returns all non-deleted pharmacies
func (r *Repository) GetAllPharmacies(ctx context.Context) ([]Pharmacy, error) {
	var pharmacies []Pharmacy

	query := `
		SELECT id, created_by, name, is_active, created_at, updated_at
		FROM pharmacies
		WHERE is_deleted = FALSE
	`

	err := r.db.SelectContext(ctx, &pharmacies, query)
	if err != nil {
		return nil, err
	}

	return pharmacies, nil
}

// GetPharmacyByID fetches a pharmacy by ID
func (r *Repository) GetPharmacyByID(ctx context.Context, id int64) (*Pharmacy, error) {
	var p Pharmacy

	query := `
		SELECT id, created_by, name, is_active, created_at, updated_at
		FROM pharmacies
		WHERE id = $1 AND is_deleted = FALSE
	`

	err := r.db.GetContext(ctx, &p, query, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &p, nil
}

// UpdatePharmacy updates name and is_active of a pharmacy
func (r *Repository) UpdatePharmacy(ctx context.Context, p *Pharmacy) error {
	query := `
		UPDATE pharmacies
		SET name = $1,
		    is_active = $2,
		    updated_at = NOW()
		WHERE id = $3 AND is_deleted = FALSE
		RETURNING updated_at
	`

	err := r.db.GetContext(ctx, &p.UpdatedAt, query, p.Name, p.IsActive, p.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("pharmacy not found")
		}
		return err
	}

	return nil
}

// DeletePharmacy performs a soft delete with a reason
func (r *Repository) DeletePharmacy(ctx context.Context, id int64, reason string) error {
	query := `
		UPDATE pharmacies
		SET is_deleted = TRUE,
		    delete_reason = $1,
		    updated_at = NOW()
		WHERE id = $2 AND is_deleted = FALSE
		RETURNING id
	`

	var deletedID int64
	err := r.db.GetContext(ctx, &deletedID, query, reason, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return errors.New("pharmacy not found")
		}
		return err
	}

	return nil
}
