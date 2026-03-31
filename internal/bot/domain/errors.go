package domain

import "errors"

var (
	ErrLinkNotFound      = errors.New("link not found")
	ErrChatAlreadyExists = errors.New("chat already exists")
	//ErrChatNotFound      = errors.New("chat not found")
	//ErrLinkAlreadyExists = errors.New("link already exists")
)
