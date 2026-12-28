package service

import (
	"context"

	"kultura-logistics/internal/domain"
)

type TripRepo interface {
	Assign(ctx context.Context, in domain.AssignInput) (domain.Trip, error)
	Start(ctx context.Context, id int) (domain.Trip, error)
	Complete(ctx context.Context, id int) (domain.Trip, error)
	Cancel(ctx context.Context, id int) (domain.Trip, error)
	Get(ctx context.Context, id int) (domain.Trip, error)
	List(ctx context.Context, status string) ([]domain.Trip, error)
}

type TripService struct {
	repo TripRepo
}

func NewTripService(repo TripRepo) *TripService {
	return &TripService{repo: repo}
}

func (s *TripService) Assign(ctx context.Context, in domain.AssignInput) (domain.Trip, error) {
	return s.repo.Assign(ctx, in)
}

func (s *TripService) Start(ctx context.Context, id int) (domain.Trip, error) {
	return s.repo.Start(ctx, id)
}

func (s *TripService) Complete(ctx context.Context, id int) (domain.Trip, error) {
	return s.repo.Complete(ctx, id)
}

func (s *TripService) Cancel(ctx context.Context, id int) (domain.Trip, error) {
	return s.repo.Cancel(ctx, id)
}

func (s *TripService) Get(ctx context.Context, id int) (domain.Trip, error) {
	return s.repo.Get(ctx, id)
}

func (s *TripService) List(ctx context.Context, status string) ([]domain.Trip, error) {
	return s.repo.List(ctx, status)
}
