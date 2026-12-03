package phonebook_service

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

func (s *PhoneBookService) Update(ctx context.Context, p domain.PhoneBook) (domain.PhoneBook, error) {
	if err := validID(p.UID); err != nil {
		return domain.PhoneBook{}, err
	}
	if err := p.Validate(); err != nil {
		return domain.PhoneBook{}, err
	}
	return s.repository.Update(ctx, p)
}
