package phonebook_service

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

func (s *PhoneBookService) Get(ctx context.Context, id string) (domain.PhoneBook, error) {
	if err := validID(id); err != nil {
		return domain.PhoneBook{}, err
	}
	return s.repository.Get(ctx, id)
}
