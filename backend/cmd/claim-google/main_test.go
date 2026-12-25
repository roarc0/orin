package main

import (
	"database/sql"
	"os"
	"testing"

	"github.com/rs/xid"
)

func TestClaim(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := t.Context()
	newUser := func(subject string) int64 {
		var id int64
		if err := conn.QueryRowContext(ctx, "INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'test@example.test','Test') RETURNING id", subject).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	local, target := xid.New().String(), "google:"+xid.New().String()
	src, dst := newUser(local), newUser(target)
	defer conn.Exec("DELETE FROM users WHERE id IN ($1,$2)", src, dst)
	exec := func(query string, args ...any) {
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO study_settings(user_id,fsrs,retention,daily_goal) VALUES($1,true,91,15)", src)
	exec("UPDATE users SET theme='rose' WHERE id=$1", src)
	exec("INSERT INTO decks(public_id,user_id,name) VALUES($1,$2,'test')", local, src)
	exec("INSERT INTO agent_jobs(id,user_id,title,model,endpoint,target,status,step,total,work) VALUES($1,$2,'test','','',5,'cancelled','',1,'{}')", local, dst)
	if claim(ctx, conn, local, target) == nil {
		t.Fatal("merged into a nonempty account")
	}
	var id int64
	if err := conn.QueryRowContext(ctx, "SELECT user_id FROM decks WHERE public_id=$1", local).Scan(&id); err != nil || id != src {
		t.Fatal("partial transfer", err)
	}
	exec("UPDATE agent_jobs SET user_id=$1 WHERE id=$2", src, local)
	exec("INSERT INTO user_progress(user_id, slot, job_id, payload) VALUES($1,'draft/' || $2,$2,'{}')", src, local)
	if err := claim(ctx, conn, local, target); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRowContext(ctx, "SELECT d.user_id FROM decks d JOIN agent_jobs j ON j.user_id=d.user_id JOIN user_progress p ON p.user_id=d.user_id AND p.job_id=j.id JOIN users u ON u.id=d.user_id JOIN study_settings s ON s.user_id=u.id AND s.fsrs AND s.daily_goal=15 WHERE d.public_id=$1 AND u.theme='rose'", local).Scan(&id); err != nil || id != dst {
		t.Fatal("missing data", err)
	}
	if claim(ctx, conn, local, target) == nil {
		t.Fatal("repeat claim succeeded")
	}
}
