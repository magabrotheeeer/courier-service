package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
	sb sq.StatementBuilderType
}

func New(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
		sb: sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (r *Repository) Close() { r.db.Close() }

func (r *Repository) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	q := r.sb.
		Select("id", "name", "phone", "status").
		From("couriers").
		Where(sq.Eq{"id": id}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var res models.Courier
	err = r.db.QueryRow(ctx, sql, args...).Scan(&res.ID, &res.Name, &res.Phone, &res.Status)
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
	q := r.sb.
		Select("id", "name", "phone", "status").
		From("couriers").
		OrderBy("id ASC")

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, sql, args...)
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

func (r *Repository) CreateCourier(ctx context.Context, m *models.Courier) (int, error) {
	q := r.sb.
		Insert("couriers").
		Columns("name", "phone", "status").
		Values(m.Name, m.Phone, m.Status).
		Suffix("RETURNING id")

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var id int
	err = r.db.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		switch {
		case errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation:
			return 0, fmt.Errorf("%w", errs.ErrConflict)
		default:
			return 0, err
		}
	}
	return id, nil
}

func (r *Repository) UpdateCourier(ctx context.Context, u *models.CourierUpdate) error {
	ub := r.sb.Update("couriers").Where(sq.Eq{"id": u.ID})

	if u.Name != nil {
		ub = ub.Set("name", *u.Name)
	}
	if u.Phone != nil {
		ub = ub.Set("phone", *u.Phone)
	}
	if u.Status != nil {
		ub = ub.Set("status", *u.Status)
	}
	ub = ub.Set("updated_at", sq.Expr("now()"))

	sql, args, err := ub.ToSql()
	if err != nil {
		return err
	}

	res, err := r.db.Exec(ctx, sql, args...)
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
