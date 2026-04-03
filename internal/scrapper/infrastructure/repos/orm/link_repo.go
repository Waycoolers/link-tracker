package orm

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/doug-martin/goqu/v9"
	"github.com/jackc/pgtype"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/scrapper/domain"
)

type linkRepo struct {
	db *goqu.Database
}

func (r *linkRepo) AddLink(ctx context.Context, chatID int64, url string, tags, filters []string) (*domain.TrackedLink, error) {
	var link *domain.TrackedLink

	err := r.db.WithTx(func(tx *goqu.TxDatabase) error {
		var exists bool
		_, err := tx.From("chats").Select(goqu.L("1")).Where(goqu.C("chat_id").Eq(chatID)).Executor().ScanValContext(ctx, &exists)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ErrChatNotFound
		}

		linkRecord := goqu.Record{"url": url}
		query := tx.Insert("links").Rows(linkRecord).OnConflict(goqu.DoUpdate("url", linkRecord)).Returning("id")
		var linkID int64
		if _, err = query.Executor().ScanValContext(ctx, &linkID); err != nil {
			return err
		}

		update := tx.Update("links").
			Set(goqu.Record{"last_event_at": goqu.L("NOW()")}).
			Where(goqu.C("id").Eq(linkID))
		if _, err = update.Executor().ExecContext(ctx); err != nil {
			return err
		}

		subRecord := goqu.Record{"chat_id": chatID, "link_id": linkID}
		subQuery := tx.Insert("subscriptions").Rows(subRecord).OnConflict(goqu.DoNothing()).Returning("id")
		var subID int64
		found, err := subQuery.Executor().ScanValContext(ctx, &subID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrLinkAlreadyExists
		}

		_, err = tx.Delete("tags").Where(goqu.C("subscription_id").Eq(subID)).Executor().ExecContext(ctx)
		if err != nil {
			return err
		}
		_, err = tx.Delete("filters").Where(goqu.C("subscription_id").Eq(subID)).Executor().ExecContext(ctx)
		if err != nil {
			return err
		}

		// Вставляем новые теги и фильтры
		for _, tag := range tags {
			tagRecord := goqu.Record{"subscription_id": subID, "tag": tag}
			if _, err = tx.Insert("tags").Rows(tagRecord).Executor().ExecContext(ctx); err != nil {
				return err
			}
		}
		for _, filter := range filters {
			filterRecord := goqu.Record{"subscription_id": subID, "filter": filter}
			if _, err = tx.Insert("filters").Rows(filterRecord).Executor().ExecContext(ctx); err != nil {
				return err
			}
		}

		link = &domain.TrackedLink{
			URL:         url,
			Tags:        tags,
			Filters:     filters,
			LastChecked: time.Now(),
		}
		return nil
	})

	return link, err
}

func (r *linkRepo) RemoveLink(ctx context.Context, chatID int64, url string) error {
	return r.db.WithTx(func(tx *goqu.TxDatabase) error {
		var linkID int64
		found, err := tx.From("links").
			Select("id").
			Where(goqu.C("url").Eq(url)).
			ScanValContext(ctx, &linkID)
		if err != nil {
			return err
		}
		if !found {
			return domain.ErrLinkNotFound
		}

		delSub := tx.Delete("subscriptions").
			Where(goqu.C("chat_id").Eq(chatID), goqu.C("link_id").Eq(linkID))
		res, err := delSub.Executor().ExecContext(ctx)
		if err != nil {
			return err
		}
		rows, _ := res.RowsAffected()
		if rows == 0 {
			return domain.ErrLinkNotFound
		}

		var subCount int
		countQuery := tx.From("subscriptions").
			Where(goqu.C("link_id").Eq(linkID)).
			Select(goqu.COUNT("*"))
		_, err = countQuery.Executor().ScanValContext(ctx, &subCount)
		if err != nil {
			return err
		}

		if subCount == 0 {
			delLink := tx.Delete("links").Where(goqu.C("id").Eq(linkID))
			_, err = delLink.Executor().ExecContext(ctx)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *linkRepo) GetLinks(ctx context.Context, chatID int64) ([]*domain.TrackedLink, error) {
	query := r.db.From(goqu.T("subscriptions").As("s")).
		Join(goqu.T("links").As("l"), goqu.On(goqu.Ex{"s.link_id": goqu.I("l.id")})).
		LeftJoin(goqu.T("tags").As("t"), goqu.On(goqu.Ex{"s.id": goqu.I("t.subscription_id")})).
		LeftJoin(goqu.T("filters").As("f"), goqu.On(goqu.Ex{"s.id": goqu.I("f.subscription_id")})).
		Where(goqu.I("s.chat_id").Eq(chatID)).
		Select(
			goqu.I("l.url"),
			goqu.I("l.last_checked_at"),
			goqu.L("COALESCE(array_agg(DISTINCT t.tag) FILTER (WHERE t.tag IS NOT NULL), '{}')").As("tags"),
			goqu.L("COALESCE(array_agg(DISTINCT f.filter) FILTER (WHERE f.filter IS NOT NULL), '{}')").As("filters"),
		).
		GroupBy(goqu.I("l.id"), goqu.I("l.url"), goqu.I("l.last_checked_at"))

	rows, err := query.Executor().QueryContext(ctx)
	if err != nil {
		slog.Error("GetLinks err", "error", err)
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			return
		}
	}(rows)

	var links []*domain.TrackedLink
	for rows.Next() {
		var link domain.TrackedLink
		var tags, filters pgtype.TextArray
		err = rows.Scan(&link.URL, &link.LastChecked, &tags, &filters)
		if err != nil {
			return nil, err
		}
		link.Tags = textArrayToStrings(tags)
		link.Filters = textArrayToStrings(filters)
		links = append(links, &link)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return links, nil
}

func (r *linkRepo) UpdateLastChecked(ctx context.Context, url string, t time.Time) error {
	update := r.db.Update("links").
		Set(goqu.Record{"last_checked_at": t}).
		Where(goqu.C("url").Eq(url))
	result, err := update.Executor().ExecContext(ctx)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}

func (r *linkRepo) GetChatsByLink(ctx context.Context, url string) ([]int64, error) {
	query := r.db.From(goqu.T("subscriptions").As("s")).
		Join(goqu.T("links").As("l"), goqu.On(goqu.Ex{"s.link_id": goqu.I("l.id")})).
		Where(goqu.I("l.url").Eq(url)).
		Select(goqu.I("s.chat_id"))

	rows, err := query.Executor().QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err = rows.Close()
		if err != nil {
			return
		}
	}(rows)

	var chatIDs []int64
	for rows.Next() {
		var chatID int64
		if err = rows.Scan(&chatID); err != nil {
			return nil, err
		}
		chatIDs = append(chatIDs, chatID)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return chatIDs, nil
}

func (r *linkRepo) GetSubscriptionID(ctx context.Context, chatID int64, url string) (int64, error) {
	var subID int64
	subsTable := goqu.T("subscriptions").As("s")
	linksTable := goqu.T("links").As("l")
	query := r.db.From(subsTable).
		Join(linksTable, goqu.On(goqu.Ex{"s.link_id": goqu.I("l.id")})).
		Where(goqu.I("s.chat_id").Eq(chatID), goqu.I("l.url").Eq(url)).
		Select(goqu.I("s.id"))

	found, err := query.Executor().ScanValContext(ctx, &subID)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, domain.ErrSubscriptionNotFound
	}
	return subID, nil
}

func textArrayToStrings(arr pgtype.TextArray) []string {
	if arr.Status != pgtype.Present {
		return []string{}
	}
	res := make([]string, len(arr.Elements))
	for i, e := range arr.Elements {
		res[i] = e.String
	}
	return res
}

func (r *linkRepo) GetLinksBatch(ctx context.Context, limit int, offset int) ([]*domain.TrackedLink, error) {
	query := r.db.From("links").
		Select(
			goqu.I("url"),
			goqu.I("last_checked_at"),
			goqu.I("last_event_at"),
		).
		Order(goqu.I("id").Asc()).
		Limit(uint(limit)).
		Offset(uint(offset))

	rows, err := query.Executor().QueryContext(ctx)
	if err != nil {
		return nil, err
	}
	defer func(rows *sql.Rows) {
		_ = rows.Close()
	}(rows)

	var links []*domain.TrackedLink
	for rows.Next() {
		var link domain.TrackedLink
		if err = rows.Scan(&link.URL, &link.LastChecked, &link.LastEventAt); err != nil {
			return nil, err
		}
		link.Tags = []string{}
		link.Filters = []string{}
		links = append(links, &link)
	}
	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return links, nil
}

func (r *linkRepo) UpdateLastEvent(ctx context.Context, url string, t time.Time) error {
	update := r.db.Update("links").
		Set(goqu.Record{"last_event_at": t}).
		Where(goqu.C("url").Eq(url))
	result, err := update.Executor().ExecContext(ctx)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return domain.ErrLinkNotFound
	}
	return nil
}
