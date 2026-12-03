package phonebook_repository_postgres

import (
	"context"

	domain "phonebook-app/phonebook-app/internal/core/domain"
)

func (r *PhonebookRepository) Get(ctx context.Context, id string) (domain.PhoneBook, error) {
	return scan(r.pool.QueryRow(ctx, `
		SELECT m.uid::text,
		f.f_value,
		n.n_value,
		o.o_value,
		s.s_value,
		m.bldn,
		m.bldn_k,
		m.appr,
		telephone
		FROM main m
		LEFT JOIN fam f ON f.f_id = m.fam
		LEFT JOIN name_ n ON n.n_id = m.name_
		LEFT JOIN otc o ON o.o_id = m.otc
		LEFT JOIN street s ON s.s_id = m.street
		WHERE m.uid = $1
	`, id))
}
