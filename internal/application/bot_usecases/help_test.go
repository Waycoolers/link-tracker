package bot_usecases

import (
	"context"
	"testing"

	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/bot/commands"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"
)

func TestUseCase_Help(t *testing.T) {
	uc, err := New(&mockUserRepo{user: nil})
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
