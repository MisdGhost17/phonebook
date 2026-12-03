package phonebook_repository_postgres

import (
	"context"
	"errors"

	domain "phonebook-app/phonebook-app/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

func (r *PhonebookRepository) Update(ctx context.Context, p domain.PhoneBook) (domain.PhoneBook, error) {
	var famID int
	err := r.pool.QueryRow(
		ctx,
		`
			SELECT f_id
			FROM fam
			WHERE f_value = $1
			ORDER BY f_id
			LIMIT 1
		`,
		p.Fam,
	).Scan(&famID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(
			ctx,
			`
				INSERT INTO fam (f_value)
				VALUES ($1)
				RETURNING f_id
			`,
			p.Fam,
		).Scan(&famID)
	}

	if err != nil {
		return p, translate(err)
	}

	var nameID int
	err = r.pool.QueryRow(
		ctx,
		`
			SELECT n_id
			FROM name_
			WHERE n_value = $1
			ORDER BY n_id
			LIMIT 1
		`,
		p.Name,
	).Scan(&nameID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(
			ctx,
			`
				INSERT INTO name_ (n_value)
				VALUES ($1)
				RETURNING n_id
			`,
			p.Name,
		).Scan(&nameID)
	}

	if err != nil {
		return p, translate(err)
	}

	var otcID int
	err = r.pool.QueryRow(
		ctx,
		`
			SELECT o_id
			FROM otc
			WHERE o_value = $1
			ORDER BY o_id
			LIMIT 1
		`,
		p.Otc,
	).Scan(&otcID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(
			ctx,
			`
				INSERT INTO otc (o_value)
				VALUES ($1)
				RETURNING o_id
			`,
			p.Otc,
		).Scan(&otcID)
	}

	if err != nil {
		return p, translate(err)
	}

	var streetID int
	err = r.pool.QueryRow(ctx,
		`
			SELECT s_id
			FROM street
			WHERE s_value = $1
			ORDER BY s_id
			LIMIT 1
		`,
		p.Street,
	).Scan(&streetID)

	if errors.Is(err, pgx.ErrNoRows) {
		err = r.pool.QueryRow(
			ctx,
			`
				INSERT INTO street (s_value)
				VALUES ($1)
				RETURNING s_id
			`,
			p.Street,
		).Scan(&streetID)
	}

	if err != nil {
		return p, translate(err)
	}

	err = r.pool.QueryRow(
		ctx,
		`
			UPDATE main
			SET fam = $1,
				name_ = $2,
				otc = $3,
				street = $4,
				bldn = $5,
				bldn_k = $6,
				appr = $7,
				telephone = $8
			WHERE UID = $9
			RETURNING uid::text
		`,
		famID, nameID, otcID, streetID, p.Building, p.BuildingK, p.Appr, p.Telephone, p.UID,
	).Scan(&p.UID)

	return p, translate(err)
}
