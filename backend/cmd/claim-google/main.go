package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/roarc/orin/backend/internal/config"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: just claim-google ACCOUNT_ID")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.AuthMode != "google" {
		log.Fatal("switch to AUTH_MODE=google and sign in first")
	}
	conn, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := claim(ctx, conn, cfg.DevAuthSubject, os.Args[1]); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Local library transferred. Reload Orin to open it.")
}

// Only an operator with database access can move a library. No first-login claim.
func claim(ctx context.Context, conn *sql.DB, localSubject, account string) error {
	if localSubject == "" || strings.HasPrefix(localSubject, "google:") {
		return errors.New("expected a development subject")
	}
	tx, err := conn.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var src, dst int64
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE external_subject=$1 FOR UPDATE", localSubject).Scan(&src); err != nil {
		return fmt.Errorf("local account lookup: %w", err)
	}
	if err := tx.QueryRowContext(ctx, "SELECT id FROM users WHERE public_id=$1 AND external_subject LIKE 'google:%' FOR UPDATE", account).Scan(&dst); err != nil {
		return fmt.Errorf("Google account lookup: %w", err)
	}
	var moved int64
	for _, table := range []string{"decks", "transfer_jobs", "review_undo", "agent_jobs", "agent_documents"} {
		var used bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT FROM "+table+" WHERE user_id=$1)", dst).Scan(&used); err != nil {
			return err
		}
		if used {
			return errors.New("destination already has data, no changes made")
		}
		result, err := tx.ExecContext(ctx, "UPDATE "+table+" SET user_id=$1 WHERE user_id=$2", dst, src)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		moved += n
	}
	if moved == 0 {
		return errors.New("no local library to transfer")
	}
	// Keep study and proposal drafts with their library. Preserve unrelated request text.
	if _, err := tx.ExecContext(ctx, `UPDATE user_progress SET user_id=$2
 WHERE user_id=$1 AND (job_id IS NOT NULL OR slot='study')`, src, dst); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE study_settings SET user_id=$2 WHERE user_id=$1
 AND NOT EXISTS (SELECT 1 FROM study_settings WHERE user_id=$2)`, src, dst); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE users SET (theme,primary_color,secondary_color)=(SELECT theme,primary_color,secondary_color FROM users WHERE id=$1) WHERE id=$2 AND theme=''", src, dst); err != nil {
		return err
	}
	return tx.Commit()
}
