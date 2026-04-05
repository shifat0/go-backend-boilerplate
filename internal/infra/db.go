package infra

import (
	"fmt"
	"log/slog"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"github.com/shifat0/pharmacy-management/internal/config"
)

func InitDB(logger *slog.Logger) (*sqlx.DB, error) {
	cfg := config.LoadConfig()

	postgresConnStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DB_HOST,
		cfg.DB_PORT,
		cfg.DB_USER,
		cfg.DB_PASSWORD,
		cfg.DB_NAME,
	)

	db, err := sqlx.Connect("postgres", postgresConnStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect db: %w", err)
	}

	logger.Info("Database connected successfully!")
	return db, nil
}
