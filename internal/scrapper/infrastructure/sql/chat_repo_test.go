package sql_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sql"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/testhelpers"
)

type fixture struct {
	ctx   context.Context
	repo  *domain.Repo
	close func()
}

func prepare(t *testing.T) *fixture {
	t.Helper()

	ctx := context.Background()

	dsn, cleanup := testhelpers.StartPostgresContainer(ctx, t)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	repo := sql.New(pool)
	return &fixture{
		ctx:  ctx,
		repo: repo,
		close: func() {
			pool.Close()
			cleanup()
		},
	}
}

func TestChatRepo_CreateChat(t *testing.T) {
	f := prepare(t)
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	id, err := f.repo.ChatRepo.GetChatID(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetChatID failed: %v", err)
	}
	if id != 123 {
		t.Fatalf("expected id 123, got %d", id)
	}

	err = f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if !errors.Is(err, domain.ErrChatAlreadyExists) {
		t.Fatalf("expected ErrChatAlreadyExists, got %v", err)
	}
}
