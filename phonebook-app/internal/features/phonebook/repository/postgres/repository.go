package phonebook_repository_postgres

import "github.com/jackc/pgx/v5/pgxpool"

type PhonebookRepository struct {
	pool *pgxpool.Pool
}

func NewPhonebookRepository(pool *pgxpool.Pool) *PhonebookRepository {
	return &PhonebookRepository{
		pool: pool,
	}
}
