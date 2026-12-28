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

type RouteRepo struct {
	pool *pgxpool.Pool
}

func NewRouteRepo(pool *pgxpool.Pool) *RouteRepo {
	return &RouteRepo{pool: pool}
}

func (r *RouteRepo) List(ctx context.Context) ([]domain.Route, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, origin, destination, distance_km FROM routes ORDER BY id ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Route, 0)
	for rows.Next() {
		var rt domain.Route
		if err := rows.Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM); err != nil {
			return nil, fmt.Errorf("listing routes: %w", err)
		}
		list = append(list, rt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}
	return list, nil
}

func (r *RouteRepo) Create(ctx context.Context, rt domain.Route) (domain.Route, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO routes (origin, destination, distance_km) VALUES ($1, $2, $3) "+
			"RETURNING id, origin, destination, distance_km",
		rt.Origin, rt.Destination, rt.DistanceKM,
	).Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Route{}, domain.ErrOriginDestinationExists
	}
	if err != nil {
		return domain.Route{}, fmt.Errorf("creating route: %w", err)
	}
	return rt, nil
}

func (r *RouteRepo) Get(ctx context.Context, id int) (domain.Route, error) {
	var rt domain.Route
	err := r.pool.QueryRow(ctx,
		"SELECT id, origin, destination, distance_km FROM routes WHERE id = $1",
		id,
	).Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Route{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Route{}, fmt.Errorf("getting route: %w", err)
	}
	return rt, nil
}

func (r *RouteRepo) Update(ctx context.Context, id int, rt domain.Route) (domain.Route, error) {
	err := r.pool.QueryRow(ctx,
		"UPDATE routes SET (origin, destination, distance_km) = ($1, $2, $3) "+
			"WHERE id = $4 RETURNING id, origin, destination, distance_km",
		rt.Origin, rt.Destination, rt.DistanceKM, id,
	).Scan(&rt.ID, &rt.Origin, &rt.Destination, &rt.DistanceKM)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Route{}, domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Route{}, domain.ErrOriginDestinationExists
	}
	if err != nil {
		return domain.Route{}, fmt.Errorf("updating route: %w", err)
	}
	return rt, nil
}

func (r *RouteRepo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM routes WHERE id = $1", id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrRouteInUse
	}
	if err != nil {
		return fmt.Errorf("deleting route: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
