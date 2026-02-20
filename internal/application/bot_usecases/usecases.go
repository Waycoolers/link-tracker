package bot_usecases

import "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/link-tracker/internal/domain"

type UseCase struct {
	userRepo domain.UserRepo
}

func New(userRepo domain.UserRepo) (*UseCase, error) {
	return &UseCase{userRepo: userRepo}, nil
}
