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
