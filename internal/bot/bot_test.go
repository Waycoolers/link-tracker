package bot_test

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/application/bot_usecases"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/handlers"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/infrastructure/memory"
)

type testFixture struct {
	router *bot.Router
	client domain.BotClient
	ctx    context.Context
}
type mockBotClient struct {
	messages []string
}

func (c *mockBotClient) GetUpdatesChan() <-chan domain.Update {
	ch := make(chan domain.Update)
	close(ch)
	return ch
}

func (c *mockBotClient) StopReceivingUpdates() {}

func (c *mockBotClient) SendMessage(_ int64, text string) error {
	c.messages = append(c.messages, text)
	return nil
}

func (c *mockBotClient) SetCommands(_ []domain.Command) error {
	return nil
}

func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

func prepare(t *testing.T) *testFixture {
	t.Helper()
	client := &mockBotClient{}

	userRepo := memory.NewUserRepository()

	uc, err := bot_usecases.New(userRepo)
	if err != nil {
		t.Fatal(err)
	}

	handler, err := handlers.New(uc, client)
	if err != nil {
		t.Fatal(err)
	}

	router, err := bot.NewRouter(handler)
	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	return &testFixture{router: router, client: client, ctx: ctx}
}

func TestBot_UnknownCommand(t *testing.T) {
	testCases := []struct {
		name   string
		update domain.Update
	}{
		{
			name: "unknown_command",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    123,
					UserID:    123,
					Text:      "/unknown_command",
					FirstName: "Ivan",
					UserName:  "Ivan123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "text",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    111,
					UserID:    111,
					Text:      "text",
					FirstName: "Zzz",
					UserName:  "Zzz",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Привет",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    222,
					UserID:    222,
					Text:      "Привет",
					FirstName: "Test",
					UserName:  "Test123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "аоаоаоаоаоааоаоаоаооаоааоаоаоаоао",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    123,
					UserID:    123,
					Text:      "аоаоаоаоаоааоаоаоаооаоааоаоаоаоао",
					FirstName: "Ivan",
					UserName:  "Ivan123",
				},
				CallbackQuery: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.update)

			expected := "Я тебя не понимаю. Воспользуйся /help, чтобы посмотреть список доступных команд."
			message := fixture.client.(*mockBotClient).messages[0]
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}

func TestBot_HelpCommand(t *testing.T) {
	fixture := prepare(t)
	updates := []domain.Update{
		{
			Message: &domain.Message{
				ChatID:    123,
				UserID:    123,
				Text:      "/help",
				FirstName: "Ivan",
				UserName:  "Ivan123",
			},
			CallbackQuery: nil,
		},
	}

	for _, update := range updates {
		fixture.router.HandleUpdate(fixture.ctx, update)
	}

	messages := fixture.client.(*mockBotClient).messages
	botCommands := commands.Commands
	if len(messages) != len(updates) {
		t.Errorf("expected %d messages, got %d", len(updates), len(messages))
	}
	for _, message := range messages {
		for _, command := range botCommands {
			if !strings.Contains(message, command.Command) {
				t.Errorf("The /%s command is missing from the /help response\nresponse: %s", command.Command, message)
			}
		}
	}
}

func TestBot_StartCommand_NewUser(t *testing.T) {
	testCases := []struct {
		name   string
		update domain.Update
	}{
		{
			name: "Ivan",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    123,
					UserID:    123,
					Text:      "/start",
					FirstName: "Ivan",
					UserName:  "Ivan123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Zzz",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    111,
					UserID:    111,
					Text:      "/start",
					FirstName: "Zzz",
					UserName:  "Zzz",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Test",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    222,
					UserID:    222,
					Text:      "/start",
					FirstName: "Test",
					UserName:  "Test123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Mikhail",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    333,
					UserID:    333,
					Text:      "/start",
					FirstName: "Mikhail",
					UserName:  "Mikhail123",
				},
				CallbackQuery: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.update)

			expected := "Добро пожаловать в бота! Используй /help для списка команд."
			message := fixture.client.(*mockBotClient).messages[0]
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}

func TestBot_StartCommand_ExistingUser(t *testing.T) {
	testCases := []struct {
		name   string
		update domain.Update
	}{
		{
			name: "Ivan",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    123,
					UserID:    123,
					Text:      "/start",
					FirstName: "Ivan",
					UserName:  "Ivan123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Zzz",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    111,
					UserID:    111,
					Text:      "/start",
					FirstName: "Zzz",
					UserName:  "Zzz",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Test",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    222,
					UserID:    222,
					Text:      "/start",
					FirstName: "Test",
					UserName:  "Test123",
				},
				CallbackQuery: nil,
			},
		},
		{
			name: "Mikhail",
			update: domain.Update{
				Message: &domain.Message{
					ChatID:    333,
					UserID:    333,
					Text:      "/start",
					FirstName: "Mikhail",
					UserName:  "Mikhail123",
				},
				CallbackQuery: nil,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)
			firstUpdate := tc.update
			name := firstUpdate.Message.FirstName

			fixture.router.HandleUpdate(fixture.ctx, firstUpdate)
			fixture.router.HandleUpdate(fixture.ctx, tc.update)

			expected := "С возвращением, " + name + "!"
			message := fixture.client.(*mockBotClient).messages[1]
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}
