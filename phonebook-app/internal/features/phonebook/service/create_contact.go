package phonebook_service

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

func (s *PhoneBookService) Create(ctx context.Context, p domain.PhoneBook) (domain.PhoneBook, error) {
	p.UID = ""
	if err := p.Validate(); err != nil {
		return domain.PhoneBook{}, err
	}
	return s.repository.Create(ctx, p)
}
