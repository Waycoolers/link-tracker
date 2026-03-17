package commands

import (
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

var Commands = []domain.Command{
	{Command: "start", Description: "Начать работу с ботом"},
	{Command: "help", Description: "Показать список команд"},
	{Command: "track", Description: "Начать отслеживание ссылки"},
	{Command: "untrack", Description: "Прекратить отслеживание ссылки"},
	{Command: "list", Description: "Список всех отслеживаемых ссылок"},
	{Command: "cancel", Description: "Прервать процесс"},
}
