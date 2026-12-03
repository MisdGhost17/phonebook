package phonebook_service

import (
	"context"
)

func (s *PhoneBookService) Delete(ctx context.Context, id string) error {
	if err := validID(id); err != nil {
		return err
	}
	return s.repository.Delete(ctx, id)
}
