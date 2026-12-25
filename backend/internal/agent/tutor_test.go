package agent

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/rs/xid"
)

func TestLeakedCue(t *testing.T) {
	if got := leakedCue("Capital? → Rome", "<b>Rome</b>\nItaly"); got != "Capital?" {
		t.Fatal(got)
	}
	if got := leakedCue("A -> B", "Explain the transition"); got != "" {
		t.Fatal(got)
	}
}

func TestTutor(t *testing.T) {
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
	var uid int64
	if err = conn.QueryRow("INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'test','test') RETURNING id", xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	deck := xid.New().String()
	if _, err = conn.Exec("INSERT INTO decks(public_id,user_id,name) VALUES($1,$2,'PRIVATE')", deck, uid); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			io.WriteString(w, `{"data":[{"id":"test"}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "Audit this batch") {
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"findings":[{"number":1,"reason":"Ambiguous greeting","front":"Hello (daytime)","back":"Bonjour"},{"number":999,"reason":"invalid","front":"x","back":"y"}]}`}}}})
			return
		}
		if strings.Contains(string(body), "PRIVATE") || !strings.Contains(string(body), "Bonjour") {
			t.Error("wrong card context")
		}
		if strings.Contains(string(body), "test split") {
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"answer":"Split","cards":[{"front":"Good evening","back":"Bonsoir"},{"front":"Hello","back":"Bonjour (daytime)"}]}`}}}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": map[string]string{"content": `{"answer":"Greeting","cards":[{"front":"Hello","back":"Bonjour!"}]}`}}}})
	}))
	defer server.Close()
	s := New(conn, &Provider{endpoint: server.URL, model: "test", client: server.Client()})
	n, err := notes.NewService(conn).CreateNote(ctx, uid, deck, "basic0000000000000000001", map[string]string{"front": "Hello", "back": "Bonjour", "source": "PRIVATE"})
	if err != nil {
		t.Fatal(err)
	}
	cards, err := s.q.GetCardsByNoteID(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := checkFront(ctx, s.q, uid, deck, "", "<b>Hello</b>"); !errors.Is(err, ErrDuplicate) {
		t.Fatal("formatting bypassed duplicate check", err)
	}
	req := &pb.TutorRequest{CardId: cards[0].PublicID, Endpoint: server.URL, Model: "test", Question: "Explain", Action: "ask"}
	if _, err = s.Tutor(ctx, uid+1, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	out, err := s.Tutor(ctx, uid, req)
	if err != nil || out.Answer != "Greeting" || out.Proposal != nil {
		t.Fatal(out, err)
	}
	req.Action = "workspace"
	req.Conversation = []*pb.Turn{{Request: "Explain", Reply: "Greeting"}}
	handoff, e := s.Tutor(ctx, uid, req)
	if e != nil || len(handoff.Proposal.Turns) != 2 || handoff.Proposal.Turns[0].Reply != "Bonjour" || handoff.Proposal.Turns[1].Reply != "Greeting" || len(handoff.Proposal.Cards) != 0 {
		t.Fatal(handoff, e)
	}
	req.Conversation = nil
	req.Action, req.Question = "improve", "improve"
	improved, err := s.Tutor(ctx, uid, req)
	if err != nil || improved.Proposal.Cards[0].Front != "Hello" || improved.Proposal.Cards[0].NoteId != n.PublicID {
		t.Fatal(improved, err)
	}
	req.Action, req.Question = "rescue", "test split"
	rescue, err := s.Tutor(ctx, uid, req)
	if err != nil || rescue.Proposal.GetPending() != 1 || rescue.Proposal.Cards[0].NoteId != n.PublicID || rescue.Proposal.Cards[0].Front != "Hello" {
		t.Fatal(rescue, err)
	}
	req.Action, req.Question = "split", "test split"
	split, err := s.Tutor(ctx, uid, req)
	if err != nil || split.Proposal.GetPending() != 2 || split.Proposal.Cards[0].NoteId != n.PublicID || split.Proposal.Cards[0].Front != "Hello" {
		t.Fatal(split, err)
	}
	req.Action, req.Question = "rewrite", "rewrite"
	out, err = s.Tutor(ctx, uid, req)
	if err != nil || out.Proposal.GetPending() != 1 || out.Proposal.Cards[0].NoteId != n.PublicID {
		t.Fatal(out, err)
	}
	check := func(expected string) {
		t.Helper()
		var back string
		if e := conn.QueryRow("SELECT fields->>'back' FROM notes WHERE id=$1", n.ID).Scan(&back); e != nil || back != expected {
			t.Fatal(e, back)
		}
	}
	check("Bonjour")
	_, err = s.Review(ctx, uid, &pb.ReviewJobRequest{Id: out.Proposal.Id, Changes: []*pb.CardDecision{{Number: 1, Approve: true, Front: "Hello", Back: "Bonjour!"}}})
	if err != nil {
		t.Fatal(err)
	}
	check("Bonjour!")
	if _, err = conn.Exec("UPDATE cards SET lapses=3 WHERE note_id=$1", n.ID); err != nil {
		t.Fatal(err)
	}
	audit := &pb.CreateJobRequest{Endpoint: server.URL, Model: "test", Destination: deck, Audit: true}
	if _, err = s.Create(ctx, uid+1, audit); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	job, err := s.Create(ctx, uid, audit)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = conn.Exec("UPDATE agent_jobs SET status='running',claim='lease' WHERE id=$1", job.Id); err != nil {
		t.Fatal(err)
	}
	row, err := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: job.Id, UserID: uid})
	if err != nil {
		t.Fatal(err)
	}
	s.runStep(ctx, row)
	done, err := s.Get(ctx, uid, job.Id)
	if err != nil || !done.Audit || done.Status != "ready" || len(done.Cards) != 1 || done.Cards[0].NoteId != n.PublicID || !strings.Contains(done.Cards[0].Reason, "Repeated misses") {
		t.Fatal(done, err)
	}
	check("Bonjour!")
}
