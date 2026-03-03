package bot_usecases

import (
	"context"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

type mockUserRepo struct {
	user *domain.User
}

func (ur *mockUserRepo) Save(ctx context.Context, user *domain.User) error {
	ur.user = user
	return nil
}

func (ur *mockUserRepo) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	return ur.user, nil
}

func TestUseCase_Start_NewUser(t *testing.T) {
	uc, err := New(&mockUserRepo{user: nil})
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
	uc, err := New(&mockUserRepo{user: testUser})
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
