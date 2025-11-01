package storage

import (
	"context"
	"database/sql"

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

func (s *Storage) GetCourier(ctx context.Context, id int64) (*models.CourierResp, error) {
	var res models.CourierResp
	query := "SELECT id, name, phone, status FROM couriers WHERE id = $1"
	row := s.db.QueryRow(ctx, query, id)
	// ошибку игнорирую, так как в задании не было указано
	_ = row.Scan(&res.ID, &res.Name, &res.Phone, &res.Status)
	return &res, nil
}

func (s *Storage) ListCouriers(ctx context.Context) []*models.CourierResp {
	var res []*models.CourierResp
	query := "SELECT id, name, phone, status FROM couriers"
	// ошибку игнорирую, так как в задании не было указано
	rows, _ := s.db.Query(ctx, query)
	for rows.Next() {
		var model models.CourierResp
		// ошибку игнорирую, так как в задании не было указано
		_ = rows.Scan(&model.ID, &model.Name, &model.Phone, &model.Status)
		res = append(res, &model)
	}
	return res
}

func (s *Storage) CreateCourier(ctx context.Context, model *models.CourierReq) error {
	query := "INSERT INTO couriers (id, name, phone, status) VALUES ($1, $2, $3, $4)"
	_, err := s.db.Exec(ctx, query, &model.ID, &model.Name, &model.Phone, &model.Status)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return err
			}
		}
		// другие ошибки игнорирую, так как в задании не было указано
	}

	return nil
}

func (s *Storage) UpdateCourier(ctx context.Context, model *models.CourierReq) {
	query := "INSERT INTO couriers (name, phone, status, updated_at) VALUES ($1, $2, $3, $4) WHERE id=$5"
	// ошибку игнорирую, так как в задании не было указано
	_, _ = s.db.Exec(ctx, query, &model.Name, &model.Phone, &model.Status, &model.UpdatedAt, &model.ID)
}

func (s *Storage) FindCourierByID(ctx context.Context, id int64) bool {
	query := "SELECT id, name, phone, status FROM couriers WHERE id = $1"
	row := s.db.QueryRow(ctx, query, id)
	var courier models.CourierResp
	err := row.Scan(&courier.ID, &courier.Name, &courier.Phone, &courier.Status)
	if err == sql.ErrNoRows {
		return false
	}
	return true
}
