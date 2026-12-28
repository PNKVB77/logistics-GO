package service

import (
	"context"

	"kultura-logistics/internal/domain"
)

type VehicleRepo interface {
	List(ctx context.Context) ([]domain.Vehicle, error)
	Create(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error)
	Get(ctx context.Context, id int) (domain.Vehicle, error)
	Update(ctx context.Context, id int, v domain.Vehicle) (domain.Vehicle, error)
	Delete(ctx context.Context, id int) error
}

type VehicleService struct {
	repo VehicleRepo
}

func NewVehicleService(repo VehicleRepo) *VehicleService {
	return &VehicleService{repo: repo}
}

func (s *VehicleService) List(ctx context.Context) ([]domain.Vehicle, error) {
	return s.repo.List(ctx)
}

func (s *VehicleService) Create(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error) {
	v.Status = domain.StatusAvailable
	return s.repo.Create(ctx, v)
}

func (s *VehicleService) Get(ctx context.Context, id int) (domain.Vehicle, error) {
	return s.repo.Get(ctx, id)
}

func (s *VehicleService) Update(ctx context.Context, id int, v domain.Vehicle) (domain.Vehicle, error) {
	return s.repo.Update(ctx, id, v)
}

func (s *VehicleService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
