package domain

import "time"

type Repo struct {
	ChatRepo ChatRepo
	LinkRepo LinkRepo
	TagRepo  TagRepo
}

type LinkResponse struct {
	ID      int64    `db:"id"`
	URL     string   `db:"url"`
	Tags    []string `db:"tags"`
	Filters []string `db:"filters"`
}

type AddLinkRequest struct {
	Link    string   `db:"link"`
	Tags    []string `db:"tags"`
	Filters []string `db:"filters"`
}

type RemoveLinkRequest struct {
	Link string `db:"link"`
}

type ListLinksResponse struct {
	Links []LinkResponse `db:"links"`
	Size  int32          `db:"size"`
}

type LinkUpdate struct {
	ID          int64   `db:"id"`
	URL         string  `db:"url"`
	Description string  `db:"description"`
	TgChatIds   []int64 `db:"tg_chat_ids"`
}

type ApiErrorResponse struct {
	Description      string   `db:"description"`
	Code             string   `db:"code"`
	ExceptionName    string   `db:"exception_name"`
	ExceptionMessage string   `db:"exception_message"`
	Stacktrace       []string `db:"stacktrace"`
}

type TrackedLink struct {
	URL         string    `db:"url"`
	Tags        []string  `db:"tags"`
	Filters     []string  `db:"filters"`
	LastUpdated time.Time `db:"last_updated"`
}
