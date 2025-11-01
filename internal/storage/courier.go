package storage

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/lib/pq"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(context context.Context) *Storage {
	db := InitPool(context)
	return &Storage{db: db}
}

var (
	ErrNotFound = errors.New("not found")
	ErrConflict = errors.New("conflict")
)

func (s *Storage) GetCourier(ctx context.Context, id int64) (*models.CourierResp, error) {
	var res models.CourierResp
	query := "SELECT id, name, phone, status FROM couriers WHERE id = $1"
	row := s.db.QueryRow(ctx, query, id)
	if err := row.Scan(&res.ID, &res.Name, &res.Phone, &res.Status); err != nil {
		return nil, err
	}
	return &res, nil
}

// TODO отличать ошибки между друг другом
func (s *Storage) ListCouriers(ctx context.Context) ([]*models.CourierResp, error) {
	var res []*models.CourierResp
	query := "SELECT id, name, phone, status FROM couriers"
	// ошибку игнорирую, так как в задании не было указано
	rows, _ := s.db.Query(ctx, query)
	defer rows.Close()
	for rows.Next() {
		var model models.CourierResp
		// ошибку игнорирую, так как в задании не было указано
		if err := rows.Scan(&model.ID, &model.Name, &model.Phone, &model.Status); err != nil {
			return nil, err
		}
		res = append(res, &model)
	}
	return res, nil
}

func (s *Storage) CreateCourier(ctx context.Context, model *models.CourierReq) error {
	query := "INSERT INTO couriers (id, name, phone, status) VALUES ($1, $2, $3, $4)"
	_, err := s.db.Exec(ctx, query, &model.ID, &model.Name, &model.Phone, &model.Status)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return ErrConflict
			}
		}
		return err
	}

	return nil
}

func (s *Storage) UpdateCourier(ctx context.Context, model *models.CourierReq) error {
	query := "INSERT INTO couriers (name, phone, status, updated_at) VALUES ($1, $2, $3, $4) WHERE id=$5"
	_, err := s.db.Exec(ctx, query, &model.Name, &model.Phone, &model.Status, &model.UpdatedAt, &model.ID)
	if err != nil {
		return err
	}

	return nil
}

func (s *Storage) FindCourierByID(ctx context.Context, id int64) error {
	query := "SELECT id, name, phone, status FROM couriers WHERE id = $1"
	row := s.db.QueryRow(ctx, query, id)
	var courier models.CourierResp
	err := row.Scan(&courier.ID, &courier.Name, &courier.Phone, &courier.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	return nil
}
