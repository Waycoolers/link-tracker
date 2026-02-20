package commands

import tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

type Command string

var Commands = []tgbotapi.BotCommand{
	{Command: "start", Description: "Начать работу с ботом"},
	{Command: "help", Description: "Показать список команд"},
}
