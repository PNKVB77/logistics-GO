package repo

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"kultura-logistics/internal/domain"
)

type OrderRepo struct {
	pool *pgxpool.Pool
}

func NewOrderRepo(pool *pgxpool.Pool) *OrderRepo {
	return &OrderRepo{pool: pool}
}

func (r *OrderRepo) List(ctx context.Context, status string) ([]domain.Order, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, cargo_name, weight_tons, order_date, route_id, status FROM orders "+
			"WHERE ($1 = '' OR status = $1) ORDER BY id ASC",
		status,
	)
	if err != nil {
		return nil, fmt.Errorf("listing orders: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Order, 0)
	for rows.Next() {
		var ord domain.Order
		if err := rows.Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status); err != nil {
			return nil, fmt.Errorf("listing orders: %w", err)
		}
		list = append(list, ord)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing orders: %w", err)
	}
	return list, nil
}

func (r *OrderRepo) Create(ctx context.Context, ord domain.Order) (domain.Order, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO orders (cargo_name, weight_tons, order_date, route_id, status) VALUES ($1, $2, $3, $4, $5) "+
			"RETURNING id, cargo_name, weight_tons, order_date, route_id, status",
		ord.CargoName, ord.WeightTons, ord.OrderDate, ord.RouteID, ord.Status,
	).Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.Order{}, domain.ErrInvalidRouteID
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("creating order: %w", err)
	}
	return ord, nil
}

func (r *OrderRepo) Get(ctx context.Context, id int) (domain.Order, error) {
	var ord domain.Order
	err := r.pool.QueryRow(ctx,
		"SELECT id, cargo_name, weight_tons, order_date, route_id, status FROM orders WHERE id = $1",
		id,
	).Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("getting order: %w", err)
	}
	return ord, nil
}

func (r *OrderRepo) Update(ctx context.Context, id int, ord domain.Order) (domain.Order, error) {
	err := r.pool.QueryRow(ctx,
		"UPDATE orders SET (cargo_name, weight_tons, order_date, route_id, status) = ($1, $2, $3, $4, $5) "+
			"WHERE id = $6 RETURNING id, cargo_name, weight_tons, order_date, route_id, status",
		ord.CargoName, ord.WeightTons, ord.OrderDate, ord.RouteID, ord.Status, id,
	).Scan(&ord.ID, &ord.CargoName, &ord.WeightTons, &ord.OrderDate, &ord.RouteID, &ord.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Order{}, domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.Order{}, domain.ErrInvalidRouteID
	}
	if err != nil {
		return domain.Order{}, fmt.Errorf("updating order: %w", err)
	}
	return ord, nil
}

func (r *OrderRepo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM orders WHERE id = $1", id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrOrderInUse
	}
	if err != nil {
		return fmt.Errorf("deleting order: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
