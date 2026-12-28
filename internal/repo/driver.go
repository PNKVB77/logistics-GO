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

type DriverRepo struct {
	pool *pgxpool.Pool
}

func NewDriverRepo(pool *pgxpool.Pool) *DriverRepo {
	return &DriverRepo{pool: pool}
}

func (r *DriverRepo) List(ctx context.Context) ([]domain.Driver, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, full_name, phone, licence_category, status, rest_until FROM drivers ORDER BY id ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("listing drivers: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Driver, 0)
	for rows.Next() {
		var d domain.Driver
		if err := rows.Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil); err != nil {
			return nil, fmt.Errorf("listing drivers: %w", err)
		}
		list = append(list, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing drivers: %w", err)
	}
	return list, nil
}

func (r *DriverRepo) Create(ctx context.Context, d domain.Driver) (domain.Driver, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO drivers (full_name, phone, licence_category, status) VALUES ($1, $2, $3, $4) "+
			"RETURNING id, full_name, phone, licence_category, status, rest_until",
		d.FullName, d.Phone, d.LicenceCategory, d.Status,
	).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Driver{}, domain.ErrInfoExists
	}
	if err != nil {
		return domain.Driver{}, fmt.Errorf("creating driver: %w", err)
	}
	return d, nil
}

func (r *DriverRepo) Get(ctx context.Context, id int) (domain.Driver, error) {
	var d domain.Driver
	err := r.pool.QueryRow(ctx,
		"SELECT id, full_name, phone, licence_category, status, rest_until FROM drivers WHERE id = $1",
		id,
	).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Driver{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Driver{}, fmt.Errorf("getting driver: %w", err)
	}
	return d, nil
}

func (r *DriverRepo) Update(ctx context.Context, id int, d domain.Driver) (domain.Driver, error) {
	err := r.pool.QueryRow(ctx,
		"UPDATE drivers SET (full_name, phone, licence_category) = ($1, $2, $3) WHERE id = $4 "+
			"RETURNING id, full_name, phone, licence_category, status, rest_until",
		d.FullName, d.Phone, d.LicenceCategory, id,
	).Scan(&d.ID, &d.FullName, &d.Phone, &d.LicenceCategory, &d.Status, &d.RestUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Driver{}, domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Driver{}, domain.ErrInfoExists
	}
	if err != nil {
		return domain.Driver{}, fmt.Errorf("updating driver: %w", err)
	}
	return d, nil
}

func (r *DriverRepo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM drivers WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting driver: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
