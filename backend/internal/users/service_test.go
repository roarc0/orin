package users_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/users"
)

func TestProvisionUser_CreatesNewUser(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	pool, err := db.Connect(context.Background(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	q := dbsqlc.New(stdlib.OpenDBFromPool(pool))
	svc := users.NewService(q)

	p := auth.Principal{Subject: "test-subject-users-1", Email: "a@b.com", DisplayName: "Alice"}
	u, err := svc.ProvisionUser(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if u.ExternalSubject != p.Subject {
		t.Errorf("want subject %q got %q", p.Subject, u.ExternalSubject)
	}

	u2, err := svc.ProvisionUser(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if u.PublicID != u2.PublicID {
		t.Error("expected same user on second call")
	}
}
