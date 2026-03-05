package commands

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

var Commands = []domain.Command{
	{Command: "start", Description: "Начать работу с ботом"},
	{Command: "help", Description: "Показать список команд"},
}
