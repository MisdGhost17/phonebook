package phonebook_transport_http

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

type PhoneBookService interface {
	List(context.Context) ([]domain.PhoneBook, error)
	Get(context.Context, string) (domain.PhoneBook, error)
	Create(context.Context, domain.PhoneBook) (domain.PhoneBook, error)
	Update(context.Context, domain.PhoneBook) (domain.PhoneBook, error)
	Delete(context.Context, string) error
}

type PhoneBookHTTP struct {
	service PhoneBookService
}

func NewPhoneBookHTTP(service PhoneBookService) *PhoneBookHTTP {
	return &PhoneBookHTTP{service: service}
}
