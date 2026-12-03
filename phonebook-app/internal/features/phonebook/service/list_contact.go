package phonebook_service

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

func (s *PhoneBookService) List(ctx context.Context) ([]domain.PhoneBook, error) {
	return s.repository.List(ctx)
}
