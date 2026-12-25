package users_test

import (
	"context"
	"database/sql"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/auth"
	"github.com/roarc/orin/backend/internal/db"
	dbsqlc "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/users"
	"github.com/rs/xid"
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

func TestAccountThemes(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	svc := users.NewService(dbsqlc.New(conn))
	ctx := t.Context()
	a := auth.Principal{Subject: xid.New().String(), Email: "same@example.test"}
	b := auth.Principal{Subject: xid.New().String(), Email: a.Email}
	defer conn.Exec("DELETE FROM users WHERE external_subject IN ($1,$2)", a.Subject, b.Subject)
	for _, p := range []auth.Principal{a, b} {
		if _, err := svc.ProvisionUser(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	if err := svc.SetTheme(ctx, a.Subject, "mint", "#0c22aa", "#2BAD19"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetTheme(ctx, a.Subject, "invalid", "", ""); err != users.ErrTheme {
		t.Fatal("accepted invalid theme")
	}
	if err := svc.SetTheme(ctx, a.Subject, "mint", "#abcdef", "url(foo)"); err != users.ErrTheme {
		t.Fatal("accepted invalid color")
	}
	for _, p := range []auth.Principal{a, b} {
		u, err := svc.ProvisionUser(ctx, p)
		if err != nil || p == a && (u.Theme != "mint" || u.PrimaryColor != "#0c22aa" || u.SecondaryColor != "#2BAD19") || p == b && (u.Theme != "" || u.PrimaryColor != "" || u.SecondaryColor != "") {
			t.Fatal("wrong account preference", err)
		}
	}
}
