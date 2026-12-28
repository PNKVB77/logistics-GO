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

type VehicleRepo struct {
	pool *pgxpool.Pool
}

func NewVehicleRepo(pool *pgxpool.Pool) *VehicleRepo {
	return &VehicleRepo{pool: pool}
}

func (r *VehicleRepo) List(ctx context.Context) ([]domain.Vehicle, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT id, model_name, plate_number, capacity_tons, min_licence, status FROM vehicles ORDER BY id ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("listing vehicles: %w", err)
	}
	defer rows.Close()

	list := make([]domain.Vehicle, 0)
	for rows.Next() {
		var v domain.Vehicle
		if err := rows.Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status); err != nil {
			return nil, fmt.Errorf("listing vehicles: %w", err)
		}
		list = append(list, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("listing vehicles: %w", err)
	}
	return list, nil
}

func (r *VehicleRepo) Create(ctx context.Context, v domain.Vehicle) (domain.Vehicle, error) {
	err := r.pool.QueryRow(ctx,
		"INSERT INTO vehicles (model_name, plate_number, capacity_tons, min_licence, status) VALUES ($1, $2, $3, $4, $5) "+
			"RETURNING id, model_name, plate_number, capacity_tons, min_licence, status",
		v.ModelName, v.PlateNumber, v.CapacityTons, v.MinLicence, v.Status,
	).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Vehicle{}, domain.ErrPlateExists
	}
	if err != nil {
		return domain.Vehicle{}, fmt.Errorf("creating vehicle: %w", err)
	}
	return v, nil
}

func (r *VehicleRepo) Get(ctx context.Context, id int) (domain.Vehicle, error) {
	var v domain.Vehicle
	err := r.pool.QueryRow(ctx,
		"SELECT id, model_name, plate_number, capacity_tons, min_licence, status FROM vehicles WHERE id = $1",
		id,
	).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Vehicle{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.Vehicle{}, fmt.Errorf("getting vehicle: %w", err)
	}
	return v, nil
}

func (r *VehicleRepo) Update(ctx context.Context, id int, v domain.Vehicle) (domain.Vehicle, error) {
	err := r.pool.QueryRow(ctx,
		"UPDATE vehicles SET (model_name, plate_number, capacity_tons, min_licence) = ($1, $2, $3, $4) "+
			"WHERE id = $5 RETURNING id, model_name, plate_number, capacity_tons, min_licence, status",
		v.ModelName, v.PlateNumber, v.CapacityTons, v.MinLicence, id,
	).Scan(&v.ID, &v.ModelName, &v.PlateNumber, &v.CapacityTons, &v.MinLicence, &v.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Vehicle{}, domain.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return domain.Vehicle{}, domain.ErrPlateExists
	}
	if err != nil {
		return domain.Vehicle{}, fmt.Errorf("updating vehicle: %w", err)
	}
	return v, nil
}

func (r *VehicleRepo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM vehicles WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("deleting vehicle: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
