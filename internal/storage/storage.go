package storage

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(context context.Context, connection string, logger *slog.Logger) *Storage {
	db := InitPool(context, connection, logger)
	return &Storage{db: db}
}

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

func (s *Storage) GetCourier(ctx context.Context, id int64) (*models.CourierResponse, error) {
	var res models.CourierResponse
	query := "SELECT id, name, phone, status FROM couriers WHERE id = $1"
	row := s.db.QueryRow(ctx, query, id)
	err := row.Scan(&res.ID, &res.Name, &res.Phone, &res.Status)
	if err == pgx.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *Storage) ListCouriers(ctx context.Context) ([]*models.CourierResponse, error) {
	var res []*models.CourierResponse
	query := "SELECT id, name, phone, status FROM couriers"
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var model models.CourierResponse
		if err := rows.Scan(&model.ID, &model.Name, &model.Phone, &model.Status); err != nil {
			return nil, err
		}
		res = append(res, &model)
	}
	return res, nil
}

func (s *Storage) CreateCourier(ctx context.Context, model *models.CourierRequest) error {
	query := "INSERT INTO couriers (name, phone, status) VALUES ($1, $2, $3)"
	_, err := s.db.Exec(ctx, query, model.Name, model.Phone, model.Status)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return ErrConflict
			}
		}
		return err
	}
	return nil
}

func (s *Storage) UpdateCourier(ctx context.Context, model *models.CourierRequest) error {
	query := "UPDATE couriers SET name=$1, phone=$2, status=$3, updated_at=$4 WHERE id=$5"
	res, err := s.db.Exec(ctx, query, model.Name, model.Phone, model.Status, model.UpdatedAt, model.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return ErrConflict
			}
		}
		return err
	}
	if res.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
