package storage

import (
	"context"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func New(context context.Context) *Storage {
	db := InitPool(context)
	return &Storage{db: db}
}

func (s *Storage) GetCourier(ctx context.Context, id int64) (*models.Courier, error) {
	query := "SELECT * FROM couriers WHERE id = $1"
	res := s.db.QueryRow(ctx, query, id)
	_ = res.Scan()
	return nil, nil

}

func (s *Storage) ListCouriers(ctx context.Context) []*models.Courier {
	query := "SELECT * FROM couriers"
	_ = s.db.QueryRow(ctx, query)
	return nil
}

func (s *Storage) CreateCourier(ctx context.Context, model *models.Courier) error {
	query := "INSERT INTO couriers (id, name, phone, status) VALUES ($1, $2, $3, $4)"
	_, _ = s.db.Exec(ctx, query, &model.ID, &model.Name, &model.Phone, &model.Status)
	return nil
}

func (s *Storage) UpdateCourier(ctx context.Context, model *models.Courier) error {
	return nil
}

func (s *Storage) FindCourierByID(ctx context.Context, id int64) bool {
	return true
}
