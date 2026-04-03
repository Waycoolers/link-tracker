package orm

import (
	"context"
	"errors"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type chatRepo struct {
	db *goqu.Database
}

func New(db *goqu.Database) *domain.Repo {
	return &domain.Repo{
		ChatRepo: &chatRepo{
			db: db,
		},
		LinkRepo: &linkRepo{
			db: db,
		},
		TagRepo: &tagRepo{
			db: db,
		},
	}
}

func (r *chatRepo) CreateChat(ctx context.Context, id int64) error {
	query := r.db.Insert("chats").Rows(goqu.Record{"chat_id": id})
	_, err := query.Executor().ExecContext(ctx)
	if err != nil {
		if isDuplicateError(err) {
			return domain.ErrChatAlreadyExists
		}
		return err
	}
	return nil
}

func (r *chatRepo) DeleteChat(ctx context.Context, id int64) error {
	query := r.db.Delete("chats").Where(goqu.Ex{"chat_id": id})
	res, err := query.Executor().ExecContext(ctx)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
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
	query := r.db.From("chats").Select("chat_id").Where(goqu.Ex{"chat_id": chatID})

	var id int64
	found, err := query.Executor().ScanValContext(ctx, &id)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, domain.ErrChatNotFound
	}
	return id, nil
}

// UpdateChat Навряд ли будет использоваться
func (r *chatRepo) UpdateChat(ctx context.Context, newID int64, chatID int64, createdAt time.Time) error {
	query := r.db.Update("chats").Where(goqu.Ex{"chat_id": chatID}).Set(goqu.Record{"chat_id": newID, "created_at": createdAt})
	res, err := query.Executor().ExecContext(ctx)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return domain.ErrChatNotFound
	}
	return nil
}
