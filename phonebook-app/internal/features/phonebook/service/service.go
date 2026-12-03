package phonebook_service

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

type Repository interface {
	List(context.Context) ([]domain.PhoneBook, error)
	Get(context.Context, string) (domain.PhoneBook, error)
	Create(context.Context, domain.PhoneBook) (domain.PhoneBook, error)
	Update(context.Context, domain.PhoneBook) (domain.PhoneBook, error)
	Delete(context.Context, string) error
}

type PhoneBookService struct {
	repository Repository
}

func NewPhoneBookService(repository Repository) *PhoneBookService {
	return &PhoneBookService{
		repository: repository,
	}
}
