package domain

type User struct {
	UserID   int64
	Name     string
	Username string
	ChatID   int64
}

type Command struct {
	Command     string
	Description string
}

type Update struct {
	Message       *Message
	CallbackQuery *CallbackQuery
}

type Message struct {
	ChatID    int64
	UserID    int64
	UserName  string
	FirstName string
	Text      string
}

type CallbackQuery struct{}

type LinkUpdate struct {
	ID          int64   `json:"id"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
	TgChatIds   []int64 `json:"tg_chat_ids"`
}

type ApiErrorResponse struct {
	Description      string
	Code             string
	ExceptionName    string
	ExceptionMessage string
	Stacktrace       []string
}

type LinkResponse struct {
	ID      int64    `json:"id"`
	URL     string   `json:"url"`
	Tags    []string `json:"tags"`
	Filters []string `json:"filters"`
}
