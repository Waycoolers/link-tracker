package bot_usecases

import (
	"context"
)

func (uc *UseCase) UnknownCommand(_ context.Context) (string, error) {
	text := "Я тебя не понимаю. Воспользуйся /help, чтобы посмотреть список доступных команд."
	return text, nil
}
