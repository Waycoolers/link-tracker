package sql_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/orm"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/sql"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/infrastructure/testhelpers"
)

type fixture struct {
	ctx   context.Context
	repo  *domain.Repo
	close func()
}

func prepare(t *testing.T, accessType string) *fixture {
	t.Helper()

	ctx := context.Background()

	dsn, cleanup := testhelpers.StartPostgresContainer(ctx, t)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}

	var repo *domain.Repo
	switch accessType {
	case "SQL":
		repo = sql.New(pool)
	case "ORM":
		sqlDB := stdlib.OpenDBFromPool(pool)
		goquDB := goqu.New("postgres", sqlDB)
		repo = orm.New(goquDB)
	default:
		t.Fatalf("invalid access type: %s", accessType)
	}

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
	f := prepare(t, "SQL")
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

func TestChatRepo_DeleteChat(t *testing.T) {
	f := prepare(t, "SQL")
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

	err = f.repo.ChatRepo.DeleteChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("DeleteChat failed: %v", err)
	}
	_, err = f.repo.ChatRepo.GetChatID(f.ctx, 123)
	if !errors.Is(err, domain.ErrChatNotFound) {
		t.Fatalf("expected ErrChatNotFound, got %v", err)
	}
}

func TestChatRepo_GetChatID(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}

	id, err := f.repo.ChatRepo.GetChatID(f.ctx, 123)
	if err != nil {
		t.Fatalf("GetChatID failed: %v", err)
	}
	expected := int64(123)
	if id != expected {
		t.Fatalf("expected id %d, got %d", expected, id)
	}
}

func TestChatRepo_UpdateChat(t *testing.T) {
	f := prepare(t, "SQL")
	defer f.close()

	err := f.repo.ChatRepo.CreateChat(f.ctx, 123)
	if err != nil {
		t.Fatalf("CreateChat failed: %v", err)
	}
	err = f.repo.ChatRepo.UpdateChat(f.ctx, 321, 123, time.Now())
	if err != nil {
		t.Fatalf("UpdateChat failed: %v", err)
	}

	id, err := f.repo.ChatRepo.GetChatID(f.ctx, 321)
	if err != nil {
		t.Fatalf("GetChatID failed: %v", err)
	}
	expected := int64(321)
	if id != expected {
		t.Fatalf("expected id %d, got %d", expected, id)
	}
}
