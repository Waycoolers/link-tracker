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

type LinkResponse struct {
	ID      int64
	URL     string
	Tags    []string
	Filters []string
}
