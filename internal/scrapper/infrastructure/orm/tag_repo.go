package orm

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/doug-martin/goqu/v9"
)

type tagRepo struct {
	db *goqu.Database
}

func (r *tagRepo) AddTag(ctx context.Context, subscriptionID int64, tag string) error {
	query := r.db.Insert("tags").Rows(goqu.Record{"subscription_id": subscriptionID, "tag": tag}).OnConflict(goqu.DoNothing())

	_, err := query.Executor().ExecContext(ctx)
	return err
}

func (r *tagRepo) RemoveTag(ctx context.Context, subscriptionID int64, tag string) error {
	query := r.db.Delete("tags").Where(goqu.C("subscription_id").Eq(subscriptionID), goqu.C("tag").Eq(tag))

	_, err := query.Executor().ExecContext(ctx)
	return err
}

func (r *tagRepo) GetTags(ctx context.Context, subscriptionID int64) ([]string, error) {
	query := r.db.From("tags").Select("tag").Where(goqu.C("subscription_id").Eq(subscriptionID))

	rows, err := query.Executor().QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			slog.Error("rows.Close() failed on tag repo GetTags", "error", err)
		}
	}(rows)

	var tags []string
	for rows.Next() {
		var tag string
		err = rows.Scan(&tag)
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return tags, nil
}

func (r *tagRepo) ReplaceTags(ctx context.Context, subscriptionID int64, tags []string) error {
	return r.db.WithTx(func(tx *goqu.TxDatabase) error {
		del := tx.Delete("tags").Where(goqu.C("subscription_id").Eq(subscriptionID))
		_, err := del.Executor().ExecContext(ctx)
		if err != nil {
			return err
		}

		for _, tag := range tags {
			ins := tx.Insert("tags").Rows(goqu.Record{"subscription_id": subscriptionID, "tag": tag})
			_, err = ins.Executor().ExecContext(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
