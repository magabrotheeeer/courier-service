package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgerrcode"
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

func (r *Repository) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	var res models.Courier
	const q = `SELECT id, name, phone, status FROM couriers WHERE id = $1`

	err := r.db.QueryRow(ctx, q, id).Scan(&res.ID, &res.Name, &res.Phone, &res.Status)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("%w", errs.ErrNotFound)
	case err != nil:
		return nil, err
	default:
		return &res, nil
	}
}

func (r *Repository) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	const q = `SELECT id, name, phone, status FROM couriers`

	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*models.Courier
	for rows.Next() {
		var m models.Courier
		if err := rows.Scan(&m.ID, &m.Name, &m.Phone, &m.Status); err != nil {
			return nil, err
		}
		res = append(res, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Repository) CreateCourier(ctx context.Context, m *models.Courier) error {
	const q = `INSERT INTO couriers (name, phone, status) VALUES ($1, $2, $3)`

	_, err := r.db.Exec(ctx, q, m.Name, m.Phone, m.Status)
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation:
			return fmt.Errorf("%w", errs.ErrConflict)
		default:
			return err
		}
	}
	return nil
}

func (r *Repository) UpdateCourier(ctx context.Context, u *models.CourierUpdate) error {
	const q = `
		UPDATE couriers
		SET name   = COALESCE($1, name),
		    phone  = COALESCE($2, phone),
		    status = COALESCE($3, status),
		    updated_at = now()
		WHERE id = $4;
	`

	res, err := r.db.Exec(ctx, q, u.Name, u.Phone, u.Status, u.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation:
			return fmt.Errorf("%w", errs.ErrConflict)
		default:
			return err
		}
	}

	if res.RowsAffected() == 0 {
		return fmt.Errorf("%w", errs.ErrNotFound)
	}
	return nil
}
