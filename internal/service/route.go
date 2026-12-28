package service

import (
	"context"

	"kultura-logistics/internal/domain"
)

type RouteRepo interface {
	List(ctx context.Context) ([]domain.Route, error)
	Create(ctx context.Context, rt domain.Route) (domain.Route, error)
	Get(ctx context.Context, id int) (domain.Route, error)
	Update(ctx context.Context, id int, rt domain.Route) (domain.Route, error)
	Delete(ctx context.Context, id int) error
}

type RouteService struct {
	repo RouteRepo
}

func NewRouteService(repo RouteRepo) *RouteService {
	return &RouteService{repo: repo}
}

func (s *RouteService) List(ctx context.Context) ([]domain.Route, error) {
	return s.repo.List(ctx)
}

func (s *RouteService) Create(ctx context.Context, rt domain.Route) (domain.Route, error) {
	return s.repo.Create(ctx, rt)
}

func (s *RouteService) Get(ctx context.Context, id int) (domain.Route, error) {
	return s.repo.Get(ctx, id)
}

func (s *RouteService) Update(ctx context.Context, id int, rt domain.Route) (domain.Route, error) {
	return s.repo.Update(ctx, id, rt)
}

func (s *RouteService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
