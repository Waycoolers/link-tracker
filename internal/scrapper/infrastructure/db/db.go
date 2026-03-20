package db

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/config"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/orm"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sql"
)

type DB struct {
	Repos *domain.Repo
	Pool  *pgxpool.Pool
}

func New(ctx context.Context, cfg *config.DatabaseConfig) (*DB, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Name,
	)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}

	err = pool.Ping(ctx)
	if err != nil {
		return nil, err
	}

	var repos *domain.Repo
	switch cfg.AccessType {
	case "SQL":
		repos = sql.New(pool)
	case "ORM":
		goquDB, err := newGoquDB(pool)
		if err != nil {
			slog.Error("Failed to create goqu database", "error", err)
			os.Exit(1)
		}
		repos = orm.New(goquDB)
	default:
		return nil, fmt.Errorf("unsupported access type: %s", cfg.AccessType)
	}

	slog.Info("Connected to database successfully", "access type", cfg.AccessType)

	return &DB{
		Repos: repos,
		Pool:  pool,
	}, nil
}

func newGoquDB(pool *pgxpool.Pool) (*goqu.Database, error) {
	sqlDB := stdlib.OpenDBFromPool(pool)
	return goqu.New("postgres", sqlDB), nil
}

func Close(pool *pgxpool.Pool) {
	slog.Info("Closing database connection...")
	pool.Close()
}
