package service

import (
	"context"

	"kultura-logistics/internal/domain"
)

type DriverRepo interface {
	List(ctx context.Context) ([]domain.Driver, error)
	Create(ctx context.Context, d domain.Driver) (domain.Driver, error)
	Get(ctx context.Context, id int) (domain.Driver, error)
	Update(ctx context.Context, id int, d domain.Driver) (domain.Driver, error)
	Delete(ctx context.Context, id int) error
}

type DriverService struct {
	repo DriverRepo
}

func NewDriverService(repo DriverRepo) *DriverService {
	return &DriverService{repo: repo}
}

func (s *DriverService) List(ctx context.Context) ([]domain.Driver, error) {
	return s.repo.List(ctx)
}

func (s *DriverService) Create(ctx context.Context, d domain.Driver) (domain.Driver, error) {
	d.Status = domain.StatusAvailable
	d.RestUntil = nil
	return s.repo.Create(ctx, d)
}

func (s *DriverService) Get(ctx context.Context, id int) (domain.Driver, error) {
	return s.repo.Get(ctx, id)
}

func (s *DriverService) Update(ctx context.Context, id int, d domain.Driver) (domain.Driver, error) {
	return s.repo.Update(ctx, id, d)
}

func (s *DriverService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
