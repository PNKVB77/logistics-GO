package service

import (
	"context"

	"kultura-logistics/internal/domain"
)

type OrderRepo interface {
	List(ctx context.Context, status string) ([]domain.Order, error)
	Create(ctx context.Context, ord domain.Order) (domain.Order, error)
	Get(ctx context.Context, id int) (domain.Order, error)
	Update(ctx context.Context, id int, ord domain.Order) (domain.Order, error)
	Delete(ctx context.Context, id int) error
}

type OrderService struct {
	repo OrderRepo
}

func NewOrderService(repo OrderRepo) *OrderService {
	return &OrderService{repo: repo}
}

func (s *OrderService) List(ctx context.Context, status string) ([]domain.Order, error) {
	return s.repo.List(ctx, status)
}

func (s *OrderService) Create(ctx context.Context, ord domain.Order) (domain.Order, error) {
	ord.Status = domain.StatusNew
	return s.repo.Create(ctx, ord)
}

func (s *OrderService) Get(ctx context.Context, id int) (domain.Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *OrderService) Update(ctx context.Context, id int, ord domain.Order) (domain.Order, error) {
	return s.repo.Update(ctx, id, ord)
}

func (s *OrderService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
