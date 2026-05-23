package domain

type RawUpdate struct {
	ID          int64   `json:"id"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	Author      string  `json:"author"`
	TgChatIds   []int64 `json:"tg_chat_ids"`
}

type ProcessedUpdate struct {
	ID          int64   `json:"id"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	TgChatIds   []int64 `json:"tg_chat_ids"`
	Priority    string  `json:"priority"`
}
