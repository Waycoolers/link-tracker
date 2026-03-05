package domain

import "time"

type LinkResponse struct {
	ID      int64
	URL     string
	Tags    []string
	Filters []string
}

type AddLinkRequest struct {
	Link    string
	Tags    []string
	Filters []string
}

type RemoveLinkRequest struct {
	Link string
}

type ListLinksResponse struct {
	Links []LinkResponse
	Size  int32
}

type LinkUpdate struct {
	ID          int64
	URL         string
	Description string
	TgChatIds   []int64
}

type ApiErrorResponse struct {
	Description      string
	Code             string
	ExceptionName    string
	ExceptionMessage string
	Stacktrace       []string
}

type TrackedLink struct {
	URL         string
	Tags        []string
	Filters     []string
	LastUpdated time.Time
}
