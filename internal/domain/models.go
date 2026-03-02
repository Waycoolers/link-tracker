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
