package storage

import (
	"context"
	"log"
	"time"

	"github.com/Avito-courses/course-go-avito-magabrotheeeer/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	db *pgxpool.Pool
}

func InitConnection(ctx context.Context) *Storage {
	cfg, err := pgxpool.ParseConfig(getConnectionString())
	if err != nil {
		log.Fatal(err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour
	cfg.MinConns = 1

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	return &Storage{db: pool}
}

func (s *Storage) GetCourier(ctx context.Context, id int64) *models.Courier {
	query := "SELECT * FROM couriers WHERE id = $1"
	res := s.db.QueryRow(ctx, query, id)

}

func (s *Storage) ListCouriers(ctx context.Context) []*models.Courier {
	query := "SELECT * FROM couriers"
	rows := s.db.QueryRow(ctx, query)

}

func (s *Storage) CreateCourier(ctx context.Context, model *models.Courier) {
	query := "INSERT INTO couriers (id, name, phone, status) VALUES ($1, $2, $3, $4)"
	_, err := s.db.Exec(ctx, query, &model.ID, &model.Name, &model.Phone, &model.Status)
}

func (s *Storage) UpdateCourier(ctx context.Context, model *models.Courier) {
	
}
