package storage

import "github.com/jackc/pgx/v5/pgxpool"

type Storage struct {
	db *pgxpool.Conn
}

func New(db *pgxpool.Conn) *Storage{
	return &Storage{db: db}
}

