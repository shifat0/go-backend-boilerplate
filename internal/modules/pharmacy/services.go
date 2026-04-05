package pharmacy

import (
	"context"
	"log/slog"
)

type Service struct {
	repo   *Repository
	logger *slog.Logger
}

func NewService(repo *Repository, logger *slog.Logger) *Service {
	return &Service{repo: repo, logger: logger}
}

func (s *Service) CreatePharmacy(ctx context.Context, p *Pharmacy) error {
	return s.repo.CreatePharmacy(ctx, p)
}

func (s *Service) GetAllPharmacies(ctx context.Context) ([]Pharmacy, error) {
	return s.repo.GetAllPharmacies(ctx)
}

func (s *Service) GetPharmacyByID(ctx context.Context, id int64) (*Pharmacy, error) {
	return s.repo.GetPharmacyByID(ctx, id)
}

func (s *Service) UpdatePharmacy(ctx context.Context, p *Pharmacy) error {
	return s.repo.UpdatePharmacy(ctx, p)
}

func (s *Service) DeletePharmacy(ctx context.Context, id int64, reason string) error {
	return s.repo.DeletePharmacy(ctx, id, reason)
}
