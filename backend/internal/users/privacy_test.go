package users_test

import (
	"bytes"
	"database/sql"
	"errors"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/users"
	"github.com/rs/xid"
)

func TestAccountBoundaries(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("requires postgres")
	}
	ctx := t.Context()
	conn, e := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	tx, e := conn.BeginTx(ctx, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer tx.Rollback()
	s := users.NewService(db.New(tx))
	create := func() (string, int64) {
		id := xid.New().String()
		var uid int64
		if err := tx.QueryRowContext(ctx, "INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'demo@example.test',$1) RETURNING id", id).Scan(&uid); err != nil {
			t.Fatal(err)
		}
		for _, q := range []string{
			"INSERT INTO transfer_jobs(user_id,direction,format,scope,public_id) VALUES($1,'export','json','user',$2)",
			"INSERT INTO agent_documents(user_id,id,name,body) VALUES($1,$2,'test',$2)",
			"INSERT INTO decks(user_id,public_id,name) VALUES($1,$2,$2)",
			"INSERT INTO agent_jobs(user_id,id,title,model,endpoint,target,total,step,work) VALUES($1,$2,$2,'test','private-endpoint',1,1,'test','{}')",
		} {
			if _, e := tx.ExecContext(ctx, q, uid, id); e != nil {
				t.Fatal(e)
			}
		}
		return id, uid
	}
	a, uid := create()
	b, _ := create()
	bad := `{"days":1}`
	if _, e := s.SyncProgress(ctx, uid, "retention", &bad, 0); !errors.Is(e, users.ErrProgress) {
		t.Fatal(e)
	}
	data, e := s.AccountData(ctx, a)
	if e != nil || !bytes.Contains(data, []byte(a)) || bytes.Contains(data, []byte(b)) || bytes.Contains(data, []byte("private-endpoint")) {
		t.Fatal("unsafe export", e)
	}
	if e = s.DeleteAccount(ctx, a, b); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
	if e = s.DeleteAccount(ctx, a, a); e != nil {
		t.Fatal(e)
	}
	for _, table := range []string{"transfer_jobs", "agent_jobs", "decks", "agent_documents"} {
		var count int
		if e = tx.QueryRow("SELECT count(*) FROM "+table+" WHERE user_id=$1", uid).Scan(&count); e != nil || count != 0 {
			t.Fatal(table, count, e)
		}
	}
	if _, e = s.AccountData(ctx, b); e != nil {
		t.Fatal(e)
	}
}
