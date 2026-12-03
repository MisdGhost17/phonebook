package phonebook_repository_postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	domain "phonebook-app/phonebook-app/internal/core/domain"
	core_errors "phonebook-app/phonebook-app/internal/core/errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestContactLifecycle(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	r := NewPhonebookRepository(pool)
	p := domain.PhoneBook{Fam: "Тест", Name: "Анна", Telephone: "+79990001234", Street: "Лесная", Building: "1", Appr: 7}
	created, err := r.Create(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Delete(ctx, created.UID)
	got, err := r.Get(ctx, created.UID)
	if err != nil || got != created {
		t.Fatalf("get: %+v %v", got, err)
	}
	if _, err = r.Create(ctx, p); !errors.Is(err, core_errors.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}
	created.Name = "Мария"
	created.Telephone = "+79990004321"
	updated, err := r.Update(ctx, created)
	if err != nil || updated != created {
		t.Fatalf("update: %+v %v", updated, err)
	}
	items, err := r.List(ctx)
	if err != nil || len(items) != 1 {
		t.Fatalf("list: %+v %v", items, err)
	}
	if err = r.Delete(ctx, created.UID); err != nil {
		t.Fatal(err)
	}
	if _, err = r.Get(ctx, created.UID); !errors.Is(err, core_errors.ErrNotFound) {
		t.Fatalf("missing get: %v", err)
	}
	if _, err = r.Update(ctx, created); !errors.Is(err, core_errors.ErrNotFound) {
		t.Fatalf("missing update: %v", err)
	}
	if err = r.Delete(ctx, created.UID); !errors.Is(err, core_errors.ErrNotFound) {
		t.Fatalf("missing delete: %v", err)
	}
}

func TestDeleteCleansUnusedParents(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	r := NewPhonebookRepository(pool)
	first, err := r.Create(ctx, domain.PhoneBook{
		Fam: "Cleanup surname", Name: "Cleanup name", Otc: "Cleanup patronymic",
		Street: "Cleanup street", Telephone: "+79998880001",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Delete(ctx, first.UID)
	second := first
	second.Telephone = "+79998880002"
	second, err = r.Create(ctx, second)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Delete(ctx, second.UID)
	var famID, nameID, otcID, streetID int
	err = pool.QueryRow(ctx, `
		SELECT fam,
		name_,
		otc,
		street
		FROM main
		WHERE UID = $1
	`, first.UID).
		Scan(&famID, &nameID, &otcID, &streetID)
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Delete(ctx, first.UID); err != nil {
		t.Fatal(err)
	}
	got, err := r.Get(ctx, second.UID)
	if err != nil || got != second {
		t.Fatalf("shared parents changed: %+v, %v", got, err)
	}
	if err = r.Delete(ctx, second.UID); err != nil {
		t.Fatal(err)
	}
	var exists bool
	err = pool.QueryRow(ctx, `
		SELECT EXISTS
		(SELECT 1
		FROM fam
		WHERE f_id = $1)
		OR EXISTS
		(SELECT 1
		FROM name_
		WHERE n_id = $2)
		OR EXISTS
		(SELECT 1
		FROM otc
		WHERE o_id = $3)
		OR EXISTS
		(SELECT 1
		FROM street
		WHERE s_id = $4)
	`, famID, nameID, otcID, streetID).Scan(&exists)
	if err != nil || exists {
		t.Fatalf("unused parents remain: exists=%v, err=%v", exists, err)
	}
}
