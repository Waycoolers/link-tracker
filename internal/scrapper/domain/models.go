package domain

import "time"

type Repo struct {
	ChatRepo ChatRepo
	LinkRepo LinkRepo
	TagRepo  TagRepo
}

type LinkResponse struct {
	ID      int64    `db:"id" json:"id"`
	URL     string   `db:"url" json:"url"`
	Tags    []string `db:"tags" json:"tags"`
	Filters []string `db:"filters" json:"filters"`
}

type AddLinkRequest struct {
	Link    string   `db:"link" json:"link"`
	Tags    []string `db:"tags" json:"tags"`
	Filters []string `db:"filters" json:"filters"`
}

type RemoveLinkRequest struct {
	Link string `db:"link" json:"link"`
}

type ListLinksResponse struct {
	Links []LinkResponse `db:"links" json:"links"`
	Size  int32          `db:"size" json:"size"`
}

type LinkUpdate struct {
	ID          int64   `db:"id" json:"id"`
	URL         string  `db:"url" json:"url"`
	Description string  `db:"description" json:"description"`
	Author      string  `db:"author" json:"author"`
	TgChatIds   []int64 `db:"tg_chat_ids" json:"tg_chat_ids"`
}

type ApiErrorResponse struct {
	Description      string   `db:"description" json:"description"`
	Code             string   `db:"code" json:"code"`
	ExceptionName    string   `db:"exception_name" json:"exception_name"`
	ExceptionMessage string   `db:"exception_message" json:"exception_message"`
	Stacktrace       []string `db:"stacktrace" json:"stacktrace"`
}

type TrackedLink struct {
	URL         string    `db:"url" json:"url"`
	Tags        []string  `db:"tags" json:"tags"`
	Filters     []string  `db:"filters" json:"filters"`
	LastChecked time.Time `db:"last_checked" json:"last_checked"`
	LastEventAt time.Time `db:"last_event_at" json:"last_event_at"`
}

type Event struct {
	Title     string
	Author    string
	CreatedAt time.Time
	Preview   string
	Type      string // "issue", "pull_request", "answer", "comment"
}
