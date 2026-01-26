package deliveryrepository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/lib/errs"
	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	tx "github.com/Avito-courses/course-go-avito-magabrotheeeer/pkg/txmanager"
	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type DeliveryRepository struct {
	txm *tx.Manager
	sb  sq.StatementBuilderType
}

func New(txm *tx.Manager) *DeliveryRepository {
	return &DeliveryRepository{
		txm: txm,
		sb:  sq.StatementBuilder.PlaceholderFormat(sq.Dollar),
	}
}

func (dr *DeliveryRepository) CreateDelivery(ctx context.Context, mod *models.Delivery) (int, error) {

	q := dr.sb.
		Insert("delivery").
		Columns("courier_id", "order_id", "deadline").
		Values(mod.CourierID, mod.OrderID, mod.Deadline).
		Suffix("RETURNING id")

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var id int
	err = dr.txm.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (dr *DeliveryRepository) DeleteDelivery(ctx context.Context, orderID string) error {
	q := dr.sb.Delete("delivery").Where(sq.Eq{"order_id": orderID})
	sql, args, err := q.ToSql()
	if err != nil {
		return err
	}
	cmdTag, err := dr.txm.Exec(ctx, sql, args...)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("%w", errs.ErrNotFound)
	}
	return nil
}

func (dr *DeliveryRepository) FindDeliveryByOrderID(ctx context.Context, orderID string) (*models.Delivery, error) {
	q := dr.sb.
		Select("courier_id", "order_id", "deadline").
		From("delivery").
		Where(sq.Eq{"order_id": orderID})
	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}
	var res models.Delivery
	err = dr.txm.QueryRow(ctx, sql, args...).Scan(&res.CourierID, &res.OrderID, &res.Deadline)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return nil, fmt.Errorf("%w", errs.ErrNotFound)
	case err != nil:
		return nil, err
	default:
		return &res, nil
	}

}

func (dr *DeliveryRepository) FindExpiredBusyCouriers(ctx context.Context, now time.Time) ([]int64, error) {

	q := dr.sb.
		Select("c.id").
		From("couriers AS c").
		Where("c.status = ?", models.StatusBusy).
		Where(
			sq.Expr(
				"EXISTS (SELECT 1 FROM delivery d WHERE d.courier_id = c.id AND d.deadline < ?)",
				now,
			),
		)

	sql, args, err := q.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := dr.txm.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	err = rows.Err()
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return []int64{}, fmt.Errorf("%w", errs.ErrNotFound)
	case err != nil:
		return []int64{}, err
	default:
		return ids, nil
	}
}

func (dr *DeliveryRepository) SetCouriersAvailableByIDs(ctx context.Context, ids []int64, now time.Time) (int64, error) {

	q := dr.sb.
		Update("couriers").
		Set("status", models.StatusAvailable).
		Set("updated_at", now).
		Where("id = ANY(?)", ids)

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	tag, err := dr.txm.Exec(ctx, sql, args...)
	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}

func (dr *DeliveryRepository) FindCourierIDByOrderID(ctx context.Context, orderID string) (int64, error) {
	q := dr.sb.
		Select("courier_id").
		From("delivery").
		Where(sq.Eq{"order_id": orderID})

	sql, args, err := q.ToSql()
	if err != nil {
		return 0, err
	}

	var courierID int64
	err = dr.txm.QueryRow(ctx, sql, args...).Scan(&courierID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return 0, fmt.Errorf("%w", errs.ErrNotFound)
	case err != nil:
		return 0, err
	default:
		return courierID, nil
	}
}
