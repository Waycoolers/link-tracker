package bot_test

import (
	"strings"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/domain"
)

func TestBot_TrackWithCorrectLink(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "correct_link",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/track",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "https://github.com/user/repo",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "тест,успех",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[2])

			links := fixture.scrapperClient.(*mockScrapperClient).links
			if len(links) != 1 {
				t.Error("Expected 1 link, got ", len(links))
			}
		})
	}
}

func TestBot_TrackWithWrongLink(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "wrong_link",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/track",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "wrong://github.com/user/repo",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])

			expected := "Некорректная ссылка. Попробуйте ещё раз или /cancel"
			message := fixture.botClient.(*mockBotClient).messages[1]
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}

func TestBot_TrackAlreadySubscribed(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "already_subscribed",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/track",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "https://github.com/user/repo",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "тест,успех",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)
			firstUpdate0 := tc.updates[0]
			firstUpdate1 := tc.updates[1]
			firstUpdate2 := tc.updates[2]

			fixture.router.HandleUpdate(fixture.ctx, firstUpdate0)
			fixture.router.HandleUpdate(fixture.ctx, firstUpdate1)
			fixture.router.HandleUpdate(fixture.ctx, firstUpdate2)
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])

			expected := "Эта ссылка уже добавлена."
			message := fixture.botClient.(*mockBotClient).messages[4]
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}

func TestBot_ListExistingLinksWithoutTags(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "existing_links_without_tags",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/track",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "https://github.com/user/repo",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "тест,успех",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/list",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "-",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[2])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[3])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[4])

			link := tc.updates[1].Message.Text
			message := fixture.botClient.(*mockBotClient).messages[4]
			expected := "Твои отслеживаемые ссылки:"
			if !strings.HasPrefix(message, expected) {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
			if !strings.Contains(message, link) {
				t.Errorf("expected: %s\ngot: %s", link, message)
			}
		})
	}
}

func TestBot_ListWithoutLinks(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "list_without_links",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/list",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "-",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])

			message := fixture.botClient.(*mockBotClient).messages[1]
			expected := "У тебя нет отслеживаемых ссылок"
			if message != expected {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
		})
	}
}

func TestBot_ListExistingLinksWithTags(t *testing.T) {
	testCases := []struct {
		name    string
		updates []domain.Update
	}{
		{
			name: "existing_links_without_tags",
			updates: []domain.Update{
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/track",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "https://github.com/user/repo",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "тест,успех",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "/list",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
				{
					Message: &domain.Message{
						ChatID:    123,
						UserID:    123,
						Text:      "успех",
						FirstName: "Ivan",
						UserName:  "Ivan123",
					},
					CallbackQuery: nil,
				},
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := prepare(t)

			fixture.router.HandleUpdate(fixture.ctx, tc.updates[0])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[1])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[2])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[3])
			fixture.router.HandleUpdate(fixture.ctx, tc.updates[4])

			link := tc.updates[1].Message.Text
			message := fixture.botClient.(*mockBotClient).messages[4]
			expected := "Твои отслеживаемые ссылки:"
			if !strings.HasPrefix(message, expected) {
				t.Errorf("expected: %s\ngot: %s", expected, message)
			}
			if !strings.Contains(message, link) {
				t.Errorf("expected: %s\ngot: %s", link, message)
			}
		})
	}
}
