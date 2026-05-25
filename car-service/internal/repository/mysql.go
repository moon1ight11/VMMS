package repository

import (
	"car-service/internal/config"
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

type DataBase struct {
	DB            *sql.DB
	MigrationsDir string
}

// открытие соединения с базой данных
func NewStorage(cfg *config.Config) (*DataBase, error) {
	connStr := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.DBName,
	)

	db, err := sql.Open("mysql", connStr)
	if err != nil {
		return nil, fmt.Errorf("error in NewStorage: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error in NewStorage: %w", err)
	}

	return &DataBase{
		DB:            db,
		MigrationsDir: cfg.Database.MigrationsDir,
	}, nil
}

// метод DB для применения миграций
func (d *DataBase) UpMigrations() error {
	goose.SetBaseFS(nil)
	if err := goose.SetDialect("mysql"); err != nil {
		return fmt.Errorf("error in UpMigrations: %w", err)
	}

	err := goose.Up(d.DB, d.MigrationsDir)
	if err != nil {
		return fmt.Errorf("error in UpMigrations: %w", err)
	}

	return nil
}

// закрытие базы данных
func (s *DataBase) Close() error {
	return s.DB.Close()
}
