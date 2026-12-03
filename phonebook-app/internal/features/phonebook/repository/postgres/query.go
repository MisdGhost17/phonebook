package phonebook_repository_postgres

import (
	"errors"

	domain "phonebook-app/phonebook-app/internal/core/domain"
	core_errors "phonebook-app/phonebook-app/internal/core/errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func scan(row pgx.Row) (domain.PhoneBook, error) {
	var p PhoneBookModel
	err := row.Scan(
		&p.UID,
		&p.Fam,
		&p.Name,
		&p.Otc,
		&p.Street,
		&p.Building,
		&p.BuildingK,
		&p.Appr,
		&p.Telephone,
	)
	return p.domain(), translate(err)
}

func translate(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return core_errors.ErrNotFound
	}
	var e *pgconn.PgError
	if errors.As(err, &e) && e.Code == "23505" {
		return core_errors.ErrConflict
	}
	return err
}
