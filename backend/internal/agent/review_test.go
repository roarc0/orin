package agent

import (
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"testing"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
)

func TestImmediateReview(t *testing.T) {
	ctx := t.Context()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var uid int64
	if err := conn.QueryRowContext(ctx, `INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'decision@example.test','Decisions') RETURNING id`, xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, "DELETE FROM users WHERE id=$1", uid)
	s := New(conn, &Provider{model: "test"})
	seed := func(j *pb.Job, w work, status string) {
		t.Helper()
		raw, err := json.Marshal(w)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = conn.ExecContext(ctx, "UPDATE agent_jobs SET work=$1,status=$2,target=2 WHERE id=$3", raw, status, j.Id); err != nil {
			t.Fatal(err)
		}
	}
	reviewJob := func(j *pb.Job, changes ...*pb.CardDecision) *pb.Job {
		t.Helper()
		result, err := s.Review(ctx, uid, &pb.ReviewJobRequest{Id: j.Id, ReviewVersion: j.ReviewVersion, Changes: changes})
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	job, err := s.Create(ctx, uid, &pb.CreateJobRequest{Model: "test", Title: "Language", Target: 2})
	if err != nil {
		t.Fatal(err)
	}
	w := work{SuggestedDescription: "Everyday phrases", Cards: []*pb.DraftCard{{Front: "Good morning", Back: "A"}}}
	seed(job, w, "running")
	checkInbox := func(id, deck string, pending int32) {
		t.Helper()
		list, err := s.List(ctx, uid, "")
		if err != nil || len(list.Jobs) != 1 {
			t.Fatal("expected only the latest revision", list, err)
		}
		got := list.Jobs[0]
		if got.Id != id || got.Pending != pending || got.Destination != deck || (deck != "" && got.DestinationName != "Language") {
			t.Fatal("incorrect inbox summary", got)
		}
	}
	checkInbox(job.Id, "", 1)
	if foreign, err := s.List(ctx, -1, ""); err != nil || len(foreign.Jobs) != 0 {
		t.Fatal("foreign inbox", foreign, err)
	}
	one := &pb.CardDecision{Number: 1, Approve: true, Front: "Good morning", Back: "A"}
	req := &pb.ReviewJobRequest{Id: job.Id, Changes: []*pb.CardDecision{one}}
	if _, err := s.Review(ctx, -1, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign decision", err)
	}
	job = reviewJob(job, one)
	checkCount(ctx, t, conn, uid, 1, 1)
	id := job.Cards[0].AppliedNoteId
	if id == "" || job.Destination == "" || job.Description != w.SuggestedDescription {
		t.Fatal(job)
	}
	if _, err := s.Review(ctx, uid, req); !errors.Is(err, ErrVersion) {
		t.Fatal("stale tab", err)
	}
	// A later checkpoint must not replace decisions made while streaming.
	w.Cards = append(w.Cards, &pb.DraftCard{Front: "Another", Back: "B"})
	seed(job, w, "ready")
	job, err = s.Get(ctx, uid, job.Id)
	checkInbox(job.Id, job.Destination, 1)
	if err != nil || job.Pending != 1 || job.Cards[0].AppliedNoteId != id || job.Cards[1].Decision != "" {
		t.Fatal(job, err)
	}
	two := &pb.CardDecision{Number: 2, Approve: true, Front: " GOOD   morning ", Back: "B"}
	req.ReviewVersion = job.ReviewVersion
	req.Changes = []*pb.CardDecision{two}
	if _, err = s.Review(ctx, uid, req); !errors.Is(err, ErrDuplicate) {
		t.Fatal("duplicate", err)
	}
	two.Front = "Another"
	one.Back = "Updated"
	job = reviewJob(job, one, two)
	if job.Cards[0].AppliedNoteId != id || !job.Reviewed {
		t.Fatal(job)
	}
	checkCount(ctx, t, conn, uid, 1, 2)
	list, err := s.List(ctx, uid, "")
	if err != nil || !list.Jobs[0].Reviewed {
		t.Fatal(list, err)
	}
	two.Approve = false
	job = reviewJob(job, two)
	checkInbox(job.Id, job.Destination, 0)
	checkCount(ctx, t, conn, uid, 1, 1)
	child, err := s.Create(ctx, uid, &pb.CreateJobRequest{ParentId: job.Id, ReviewVersion: job.ReviewVersion, Prompt: "Change the first answer", Model: "test"})
	if err != nil || child.Destination != job.Destination || child.Description != job.Description {
		t.Fatal(child, err)
	}
	row, err := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: child.Id, UserID: uid})
	var revision work
	if err != nil || json.Unmarshal(row.Work, &revision) != nil || len(revision.Previous) != 1 || targetNote(revision.Previous[0]) != id || revision.Existing[0].NoteId != id || len(revision.Rejected) != 1 {
		t.Fatal("lost revision context", err)
	}
	revision.Cards = []*pb.DraftCard{{Front: "Morning", Back: "C", NoteId: id, OriginalFront: one.Front, OriginalBack: one.Back}}
	seed(child, revision, "ready")
	checkInbox(child.Id, job.Destination, 1)
	description := "Greetings"
	child, err = s.Review(ctx, uid, &pb.ReviewJobRequest{Id: child.Id, Description: &description, Changes: []*pb.CardDecision{{Number: 1, Approve: true, Front: "Morning", Back: "C"}}})
	if err != nil || child.Description != description || child.Cards[0].AppliedNoteId != id {
		t.Fatal(child, err)
	}
	checkCount(ctx, t, conn, uid, 1, 1)
	undo := &pb.CardDecision{Number: 1}
	req.ReviewVersion = job.ReviewVersion
	req.Changes = []*pb.CardDecision{undo}
	if _, err = s.Review(ctx, uid, req); !errors.Is(err, ErrStale) {
		t.Fatal("old proposal undid a later edit", err)
	}
	reviewJob(child, undo)
	var answer string
	if err = conn.QueryRowContext(ctx, "SELECT fields->>'back' FROM notes WHERE public_id=$1", id).Scan(&answer); err != nil || answer != one.Back {
		t.Fatal(answer, err)
	}
	job = reviewJob(job, undo)
	checkCount(ctx, t, conn, uid, 1, 0)
	job = reviewJob(job, one)
	if _, err = conn.ExecContext(ctx, "UPDATE cards SET last_reviewed_at=NOW() WHERE note_id=(SELECT id FROM notes WHERE public_id=$1)", job.Cards[0].AppliedNoteId); err != nil {
		t.Fatal(err)
	}
	req.ReviewVersion = job.ReviewVersion
	if _, err = s.Review(ctx, uid, req); !errors.Is(err, ErrStudied) {
		t.Fatal("removed studied note", err)
	}
	checkCount(ctx, t, conn, uid, 1, 1)

	// A conversation that starts with revisions still creates just one deck.
	first, err := s.Create(ctx, uid, &pb.CreateJobRequest{Model: "test", Prompt: "New deck"})
	if err != nil {
		t.Fatal(err)
	}
	original := work{Turns: []*pb.Turn{{JobId: first.Id, Request: "New deck", Reply: "Include a 10% discount"}}, Cards: []*pb.DraftCard{{Front: "Hi", Back: "A"}}}
	seed(first, original, "ready")
	next, err := s.Create(ctx, uid, &pb.CreateJobRequest{Model: "test", ParentId: first.Id, Prompt: "Revise"})
	if err != nil {
		t.Fatal(err)
	}
	seed(next, original, "ready")
	found, e := s.List(ctx, uid, "10% DISCOUNT")
	if e != nil || len(found.Jobs) != 1 || found.Jobs[0].Id != next.Id {
		t.Fatal(found, e)
	}
	foreign, e := s.List(ctx, -1, "discount")
	if e != nil || len(foreign.Jobs) != 0 {
		t.Fatal(foreign, e)
	}
	next = reviewJob(next, one)
	first, err = s.Get(ctx, uid, first.Id)
	if err != nil || first.Destination != next.Destination || first.ReviewVersion == 0 {
		t.Fatal("unlinked earlier version", first, err)
	}
	reviewJob(first, &pb.CardDecision{Number: 1, Approve: true, Front: "Hi", Back: "A"})
	checkCount(ctx, t, conn, uid, 2, 3)

	layout := `{"name":"Words","reverse":true,"fields":[{"key":"front","label":"Term","cue":true},{"key":"back","label":"Answer"},{"key":"x2","label":"Example"}]}`
	custom, e := s.Create(ctx, uid, &pb.CreateJobRequest{Model: "test", Prompt: "Structured words", Layout: layout})
	if e != nil {
		t.Fatal(e)
	}
	seed(custom, work{Layout: layout, Cards: []*pb.DraftCard{{Front: "Hi", Back: "Hello", Fields: map[string]string{"x2": "Original"}}}}, "ready")
	custom = reviewJob(custom, &pb.CardDecision{Number: 1, Approve: true, Front: "Hi", Back: "Hello", Fields: map[string]string{"x2": "Edited"}})
	id = custom.Cards[0].AppliedNoteId
	var count int
	if err = conn.QueryRow("SELECT count(*) FROM cards c JOIN notes n ON n.id=c.note_id WHERE n.public_id=$1 AND n.fields->>'x2'='Edited'", id).Scan(&count); err != nil || count != 2 {
		t.Fatal(err, count)
	}
	if _, err = conn.Exec(`UPDATE notes SET fields=fields||'{"x2":"Manual edit"}' WHERE public_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Review(ctx, uid, &pb.ReviewJobRequest{Id: custom.Id, ReviewVersion: custom.ReviewVersion, Changes: []*pb.CardDecision{undo}}); !errors.Is(err, ErrStale) {
		t.Fatal("removed manual edit", err)
	}
	if _, err = conn.Exec(`UPDATE agent_jobs SET updated_at=now()-interval '40 days' WHERE id=$1`, custom.Id); err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec(`INSERT INTO user_progress (user_id,slot,payload) VALUES ($1,'retention','{"days":30}')`, uid); err != nil {
		t.Fatal(err)
	}
	if err = s.expireJobs(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(ctx, uid, custom.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("old job not expired", err)
	}
	if _, err = s.Get(ctx, uid, first.Id); err != nil {
		t.Fatal("recent job expired", err)
	}
	checkCount(ctx, t, conn, uid, 3, 5)
}
