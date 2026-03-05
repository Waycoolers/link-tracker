package bot_usecases

import (
	"context"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

type mockUserRepo struct {
	user *domain.User
}

func (ur *mockUserRepo) Save(_ context.Context, user *domain.User) error {
	ur.user = user
	return nil
}

func (ur *mockUserRepo) FindByID(_ context.Context, _ int64) (*domain.User, error) {
	return ur.user, nil
}

func TestUseCase_Start_NewUser(t *testing.T) {
	uc, err := newBaseUseCase(&mockUserRepo{user: nil})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	text, err := uc.Start(ctx, 0, 0, "", "")
	if err != nil {
		t.Fatal(err)
	}

	expected := "Добро пожаловать в бота! Используй /help для списка команд."
	if text != expected {
		t.Errorf("expected: %s\ngot: %s", expected, text)
	}
}

func TestUseCase_Start_ExistingUser(t *testing.T) {
	testUser := &domain.User{
		UserID:   123,
		Name:     "test",
		Username: "test",
		ChatID:   123,
	}
	uc, err := newBaseUseCase(&mockUserRepo{user: testUser})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	text, err := uc.Start(ctx, 123, 123, "test", "test")
	if err != nil {
		t.Fatal(err)
	}

	expected := "С возвращением, test!"
	if text != expected {
		t.Errorf("expected: %s\ngot: %s", expected, text)
	}
}

func TestUseCase_Help(t *testing.T) {
	uc, err := newBaseUseCase(&mockUserRepo{user: nil})
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	result, err := uc.Help(ctx)
	if err != nil {
		t.Fatal(err)
	}

	expectedCommands := commands.Commands
	gotCommands := *result
	if len(gotCommands) != len(expectedCommands) {
		t.Errorf("expected %d commands, got %d", len(expectedCommands), len(gotCommands))
	}
	mapCommands := make(map[domain.Command]bool, len(gotCommands))
	for _, cmd := range expectedCommands {
		mapCommands[cmd] = true
	}
	for _, cmd := range gotCommands {
		if !mapCommands[cmd] {
			t.Errorf("unexpected command %s in result", cmd.Command)
		}
	}
}

func TestUseCase_UnknownCommand(t *testing.T) {
	uc, err := newBaseUseCase(nil)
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
