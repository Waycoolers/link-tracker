package sql

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type tagRepo struct {
	pool *pgxpool.Pool
}

func (r *tagRepo) AddTag(ctx context.Context, subscriptionID int64, tag string) error {
	const query = `INSERT INTO tags (subscription_id, tag) VALUES ($1, $2) ON CONFLICT DO NOTHING`

	_, err := r.pool.Exec(ctx, query, subscriptionID, tag)
	return err
}

func (r *tagRepo) RemoveTag(ctx context.Context, subscriptionID int64, tag string) error {
	const query = `DELETE FROM tags WHERE subscription_id = $1 AND tag = $2`

	_, err := r.pool.Exec(ctx, query, subscriptionID, tag)
	return err
}

func (r *tagRepo) GetTags(ctx context.Context, subscriptionID int64) ([]string, error) {
	const query = `SELECT tag FROM tags WHERE subscription_id = $1`
	rows, err := r.pool.Query(ctx, query, subscriptionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []string
	for rows.Next() {
		var tag string
		err = rows.Scan(&tag)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

func (r *tagRepo) ReplaceTags(ctx context.Context, subscriptionID int64, tags []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `DELETE FROM tags WHERE subscription_id = $1`, subscriptionID)
	if err != nil {
		err = tx.Rollback(ctx)
		if err != nil {
			return err
		}
		return err
	}

	for _, tag := range tags {
		_, err = tx.Exec(ctx, `INSERT INTO tags (subscription_id, tag) VALUES ($1, $2)`, subscriptionID, tag)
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
