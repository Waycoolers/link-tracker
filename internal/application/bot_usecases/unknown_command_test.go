package bot_usecases_test

import (
	"context"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot_usecases"
)

func TestUseCase_UnknownCommand(t *testing.T) {
	uc, err := bot_usecases.New(nil)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	text, err := uc.UnknownCommand(ctx)
	if err != nil {
		t.Fatal(err)
	}

	expected := "Я тебя не понимаю. Воспользуйся /help, чтобы посмотреть список доступных команд."
	if text != expected {
		t.Errorf("expected: %s\ngot: %s", expected, text)
	}
}
