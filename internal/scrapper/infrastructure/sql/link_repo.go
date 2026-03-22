package sql

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type linkRepo struct {
	pool *pgxpool.Pool
}

func (r *linkRepo) AddLink(ctx context.Context, chatID int64, url string, tags, filters []string) (*domain.TrackedLink, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM chats WHERE chat_id = $1)`, chatID).Scan(&exists)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrChatNotFound
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}

	// Вставляем ссылку или получаем её ID
	var linkID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO links (url) VALUES ($1)
		ON CONFLICT (url) DO UPDATE SET url = EXCLUDED.url
		RETURNING id
	`, url).Scan(&linkID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// Сохраняем связь чата и ссылки
	var subID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO subscriptions (chat_id, link_id) VALUES ($1, $2)
		ON CONFLICT (chat_id, link_id) DO NOTHING
		RETURNING id
	`, chatID, linkID).Scan(&subID)
	if err != nil {
		err2 := tx.Rollback(ctx)
		if err2 != nil {
			return nil, err2
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkAlreadyExists
		}
		return nil, err
	}

	// Удаляем старые теги и фильтры для этой подписки
	_, err = tx.Exec(ctx, `DELETE FROM tags WHERE subscription_id = $1`, subID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return nil, err
		}
		return nil, err
	}
	_, err = tx.Exec(ctx, `DELETE FROM filters WHERE subscription_id = $1`, subID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return nil, err
		}
		return nil, err
	}

	// Вставляем новые теги и фильтры
	for _, tag := range tags {
		_, err = tx.Exec(ctx, `
			INSERT INTO tags (subscription_id, tag) VALUES ($1, $2)
			ON CONFLICT (subscription_id, tag) DO NOTHING
		`, subID, tag)
		if err != nil {
			err = tx.Rollback(ctx)
			if err != nil {
				return nil, err
			}
			return nil, err
		}
	}

	for _, filter := range filters {
		_, err = tx.Exec(ctx, `
			INSERT INTO filters (subscription_id, filter) VALUES ($1, $2)
			ON CONFLICT (subscription_id, filter) DO NOTHING
		`, subID, filter)
		if err != nil {
			err = tx.Rollback(ctx)
			if err != nil {
				return nil, err
			}
			return nil, err
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &domain.TrackedLink{
		URL:         url,
		Tags:        tags,
		Filters:     filters,
		LastUpdated: now,
	}, nil
}

func (r *linkRepo) RemoveLink(ctx context.Context, chatID int64, url string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	var chatExists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM chats WHERE chat_id = $1)`, chatID).Scan(&chatExists)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return err
	}
	if !chatExists {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return domain.ErrChatNotFound
	}

	var linkID int64
	err = tx.QueryRow(ctx, `SELECT id FROM links WHERE url = $1`, url).Scan(&linkID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrLinkNotFound
		}
		return err
	}

	cmdTag, err := tx.Exec(ctx, `DELETE FROM subscriptions WHERE chat_id = $1 AND link_id = $2`, chatID, linkID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return domain.ErrLinkNotFound
	}

	var remaining int
	err = tx.QueryRow(ctx, `SELECT COUNT(*) FROM subscriptions WHERE link_id = $1`, linkID).Scan(&remaining)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return err
	}

	if remaining == 0 {
		_, err = tx.Exec(ctx, `DELETE FROM links WHERE id = $1`, linkID)
		if err != nil {
			err = tx.Rollback(ctx)
			if err != nil {
				return err
			}
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *linkRepo) GetLinks(ctx context.Context, chatID int64) ([]*domain.TrackedLink, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT
            l.url,
            l.last_updated_at,
            COALESCE(array_agg(DISTINCT t.tag) FILTER (WHERE t.tag IS NOT NULL), '{}') AS tags,
            COALESCE(array_agg(DISTINCT f.filter) FILTER (WHERE f.filter IS NOT NULL), '{}') AS filters
        FROM subscriptions s
        JOIN links l ON s.link_id = l.id
        LEFT JOIN tags t ON s.id = t.subscription_id
        LEFT JOIN filters f ON s.id = f.subscription_id
        WHERE s.chat_id = $1
        GROUP BY l.id, l.url, l.last_updated_at
    `, chatID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrLinkNotFound
		}
		return nil, err
	}
	defer rows.Close()

	var links []*domain.TrackedLink
	for rows.Next() {
		var link domain.TrackedLink
		var tags, filters []string
		err = rows.Scan(&link.URL, &link.LastUpdated, &tags, &filters)
		if err != nil {
			return nil, err
		}
		link.Tags = tags
		link.Filters = filters
		links = append(links, &link)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return links, nil
}

func (r *linkRepo) GetAllLinks(ctx context.Context) ([]*domain.TrackedLink, error) {
	rows, err := r.pool.Query(ctx, `SELECT url, last_updated_at FROM links`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var links []*domain.TrackedLink
	for rows.Next() {
		var link domain.TrackedLink
		if err = rows.Scan(&link.URL, &link.LastUpdated); err != nil {
			return nil, err
		}
		link.Tags = []string{}
		link.Filters = []string{}
		links = append(links, &link)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

func (r *linkRepo) UpdateLastUpdated(ctx context.Context, url string, t time.Time) error {
	cmdTag, err := r.pool.Exec(ctx, `UPDATE links SET last_updated_at = $1 WHERE url = $2`, t, url)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}

func (r *linkRepo) GetChatsByLink(ctx context.Context, url string) ([]int64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT s.chat_id
		FROM subscriptions s
		JOIN links l ON s.link_id = l.id
		WHERE l.url = $1
	`, url)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chatIDs []int64
	for rows.Next() {
		var chatID int64
		if err = rows.Scan(&chatID); err != nil {
			return nil, err
		}
		chatIDs = append(chatIDs, chatID)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return chatIDs, nil
}

func (r *linkRepo) GetSubscriptionID(ctx context.Context, chatID int64, url string) (int64, error) {
	var subID int64
	err := r.pool.QueryRow(ctx, `
        SELECT s.id FROM subscriptions s
        JOIN links l ON s.link_id = l.id
        WHERE s.chat_id = $1 AND l.url = $2
    `, chatID, url).Scan(&subID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, domain.ErrSubscriptionNotFound
		}
		return 0, err
	}
	return subID, nil
}
