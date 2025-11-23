package courierrepository

import (
	"context"
	"errors"
	"fmt"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type CourierRepository struct {
	txm *tx.Manager
	sb  sq.StatementBuilderType
}

func NewCourierRepository(txm *tx.Manager) *CourierRepository {
	return &CourierRepository{
		txm: txm,
		sb:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (cr *CourierRepository) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	q := cr.sb.
		Select("id", "name", "phone", "status", "transport_type").
		From("couriers").
		Where(sq.Eq{"id": id}).
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	var res models.Courier
	err = cr.txm.QueryRow(ctx, sql, args...).Scan(&res.ID, &res.Name, &res.Phone, &res.Status, &res.Transport)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("%w", errs.ErrNotFound)
	case err != nil:
		return nil, err
	default:
		return &res, nil
	}
}

func (cr *CourierRepository) ListCouriers(ctx context.Context) ([]*models.Courier, error) {
	q := cr.sb.
		Select("id", "name", "phone", "status", "transport_type").
		From("couriers").
		OrderBy("id ASC")

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := cr.txm.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []*models.Courier
	for rows.Next() {
		var m models.Courier
		if err := rows.Scan(&m.ID, &m.Name, &m.Phone, &m.Status, &m.Transport); err != nil {
			return nil, err
		}
		res = append(res, &m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return res, nil
}

func (cr *CourierRepository) CreateCourier(ctx context.Context, m *models.Courier) (int, error) {
	q := cr.sb.
		Insert("couriers").
		Columns("name", "phone", "status", "transport_type").
		Values(m.Name, m.Phone, m.Status, m.Transport).
		Suffix("RETURNING id")

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var id int
	err = cr.txm.QueryRow(ctx, sql, args...).Scan(&id)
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

func (cr *CourierRepository) UpdateCourier(ctx context.Context, u *models.CourierUpdate) error {
	ub := cr.sb.Update("couriers").Where(sq.Eq{"id": u.ID})

	if u.Name != nil {
		ub = ub.Set("name", *u.Name)
	}
	if u.Phone != nil {
		ub = ub.Set("phone", *u.Phone)
	}
	if u.Status != nil {
		ub = ub.Set("status", *u.Status)
	}
	if u.Transport != nil {
		ub = ub.Set("transport_type", *u.Transport)
	}
	ub = ub.Set("updated_at", sq.Expr("now()"))

	sql, args, err := ub.ToSql()
	if err != nil {
		return err
	}

	res, err := cr.txm.Exec(ctx, sql, args...)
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

func (cr *CourierRepository) FindAvailableCourierWithMinCompleted(ctx context.Context, status models.CourierStatus) (int, error) {
	q := cr.sb.
		Select("id").
		From("couriers").
		Where(sq.Eq{"status": status}).
		OrderBy("completed_deliveries_total ASC", "id ASC").
		Limit(1)

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var id int
	err = cr.txm.QueryRow(ctx, sql, args...).Scan(&id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, fmt.Errorf("%w", errs.ErrConflict)
	case err != nil:
		return 0, err
	default:
		return id, nil
	}
}

func (cr *CourierRepository) IncrementCompletedDeliveriesTotal(ctx context.Context, ID int) error {
	q := cr.sb.
		Update("couriers").
		Set("completed_deliveries_total", sq.Expr("completed_deliveries_total + 1")).
		Where(sq.Eq{"id": ID})
	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}
	tag, err := cr.txm.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}
