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
	LastUpdated time.Time `db:"last_updated" json:"last_updated"`
}
