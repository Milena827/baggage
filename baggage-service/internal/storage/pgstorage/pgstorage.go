package pgstorage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGstorage struct {
	db *pgxpool.Pool
}

func NewPGStorge(connString string) (*PGstorage, error) {
	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига бд")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения к бд")
	}

	storage := &PGstorage{
		db: db,
	}

	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (s *PGstorage) initTables() error {
	sql := `
    CREATE TABLE IF NOT EXISTS baggage (
        id SERIAL PRIMARY KEY,
        owner_name VARCHAR(100) NOT NULL,
        flight_number VARCHAR(20) NOT NULL,
        status VARCHAR(50) DEFAULT 'registered',
        current_location VARCHAR(255),
        created_at TIMESTAMP DEFAULT NOW(),
        updated_at TIMESTAMP DEFAULT NOW()
    )`
	_, err := s.db.Exec(context.Background(), sql)
	if err != nil {
		return errors.Wrap(err, "ошибка создания таблицы")
	}
	return nil
}

func (s *PGstorage) Close() {
	s.db.Close()
}
