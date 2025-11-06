package repository

import (
	"context"
	"errors"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (s *Repository) Close() {
	s.db.Close()
}


func (s *Repository) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	var res models.Courier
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

func (s *Repository) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	var res []*models.Courier
	query := "SELECT id, name, phone, status FROM couriers"
	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var model models.Courier
		if err := rows.Scan(&model.ID, &model.Name, &model.Phone, &model.Status); err != nil {
			return nil, err
		}
		res = append(res, &model)
	}
	return res, nil
}

func (s *Repository) CreateCourier(ctx context.Context, model *models.Courier) error {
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

func (s *Repository) UpdateCourier(ctx context.Context, model *models.CourierUpdate) error {
	query := `UPDATE couriers
	SET name = COALESCE($1, name),
		phone = COALESCE($2, phone),
	 	status = COALESCE($3, status),
		updated_at = now()
	WHERE id=$4`
	res, err := s.db.Exec(ctx, query, model.Name, model.Phone, model.Status, model.ID)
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
