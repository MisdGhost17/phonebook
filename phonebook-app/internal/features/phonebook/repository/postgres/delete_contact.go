package phonebook_repository_postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *PhonebookRepository) Delete(ctx context.Context, id string) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		return deleteContact(ctx, tx, id)
	})
}

func deleteContact(ctx context.Context, tx pgx.Tx, id string) error {
	var famID, nameID, otcID, streetID pgtype.Int4
	err := tx.QueryRow(ctx, `
		DELETE
		FROM main
		WHERE UID = $1
		RETURNING fam,
		name_,
		otc,
		street
	`, id).Scan(&famID, &nameID, &otcID, &streetID)
	if err != nil {
		return translate(err)
	}

	_, err = tx.Exec(ctx, `
		DELETE
		FROM fam
		WHERE f_id = $1
		AND NOT EXISTS
		(SELECT 1
		FROM main
		WHERE fam = $1)
	`, famID)
	if err != nil {
		return fmt.Errorf("delete unused fam: %w", err)
	}

	_, err = tx.Exec(ctx, `
		DELETE
		FROM name_
		WHERE n_id = $1
		AND NOT EXISTS
		(SELECT 1
		FROM main
		WHERE name_ = $1)
	`, nameID)
	if err != nil {
		return fmt.Errorf("delete unused name_: %w", err)
	}

	_, err = tx.Exec(ctx, `
		DELETE
		FROM otc
		WHERE o_id = $1
		AND NOT EXISTS
		(SELECT 1
		FROM main
		WHERE otc = $1)
	`, otcID)
	if err != nil {
		return fmt.Errorf("delete unused otc: %w", err)
	}

	_, err = tx.Exec(ctx, `
		DELETE
		FROM street
		WHERE s_id = $1
		AND NOT EXISTS
		(SELECT 1
		FROM main
		WHERE street = $1)
	`, streetID)
	if err != nil {
		return fmt.Errorf("delete unused street: %w", err)
	}

	return nil
}
