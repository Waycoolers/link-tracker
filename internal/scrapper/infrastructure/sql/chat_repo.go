package sql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type chatRepo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *domain.Repo {
	return &domain.Repo{
		ChatRepo: &chatRepo{
			pool: pool,
		},
		LinkRepo: &linkRepo{
			pool: pool,
		},
		TagRepo: &tagRepo{
			pool: pool,
		},
	}
}

func (r *chatRepo) CreateChat(ctx context.Context, id int64) error {
	const query = `INSERT INTO chats (chat_id) VALUES ($1)`

	_, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		if isDuplicateError(err) {
			return domain.ErrChatAlreadyExists
		}
		return err
	}
	return nil
}

func (r *chatRepo) DeleteChat(ctx context.Context, id int64) error {
	const query = `DELETE FROM chats WHERE chat_id = $1`

	cmdTag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrChatNotFound
	}
	return nil
}

func isDuplicateError(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == pgerrcode.UniqueViolation
	}
	return false
}

func (r *chatRepo) GetChatID(ctx context.Context, chatID int64) (int64, error) {
	const query = `SELECT chat_id FROM chats WHERE chat_id = $1`

	var id int64
	err := r.pool.QueryRow(ctx, query, chatID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrChatNotFound
		}
		return 0, err
	}
	return id, nil
}

// UpdateChat Навряд ли будет использоваться
func (r *chatRepo) UpdateChat(ctx context.Context, newID int64, chatID int64, createdAt time.Time) error {
	const query = `UPDATE chats SET chat_id = $1, created_at = $2 WHERE chat_id = $3`

	cmdTag, err := r.pool.Exec(ctx, query, newID, createdAt, chatID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrChatNotFound
	}
	return nil
}
