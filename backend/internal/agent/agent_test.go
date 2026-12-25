package agent

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
)

func TestSectionBoundaries(t *testing.T) {
	text := strings.Repeat("星", 7300) + " " + strings.Repeat("日", 2000)
	parts := split(&pb.Document{Name: "notes", Text: text})
	if len(parts) != 2 || parts[0].Text+" "+parts[1].Text != text || parts[1].Name != "notes · 2/2" {
		t.Fatal("split lost source information")
	}
}

func TestConnection(t *testing.T) {
	var probes atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probes.Add(1)
		if r.Header.Get("Authorization") != "Bearer test" || r.URL.Path != "/v1/models" {
			t.Error("wrong credentials or path")
		}
		fmt.Fprint(w, `{"data":[{"id":"shared"}]}`)
	}))
	defer server.Close()
	t.Setenv("ORIN_AI_URL", server.URL+"/v1")
	t.Setenv("ORIN_AI_MODEL", "shared")
	t.Setenv("ORIN_AI_KEY", "test")
	provider, err := FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	if m := provider.Status(t.Context(), true); m.Status != "ready" || m.CanStart || probes.Load() != 1 {
		t.Fatal(m)
	}
	provider.model = "other"
	if m := provider.Status(t.Context(), true); m.Status != "mismatch" || m.CanStart {
		t.Fatal(m)
	}
	for _, invalid := range []string{"http://example.test/v1", "https://secret@example.test/v1", "https://example.test/v1?key=x"} {
		t.Setenv("ORIN_AI_URL", invalid)
		if _, err := FromEnv(true); err == nil {
			t.Error("unsafe endpoint accepted")
		}
	}
}

type fakeSearch func(*http.Request) (*http.Response, error)

func (f fakeSearch) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSearchScope(t *testing.T) {
	for _, key := range []string{"", "test"} {
		p := &Provider{searchKey: key, client: &http.Client{Transport: fakeSearch(func(r *http.Request) (*http.Response, error) {
			data := `{"pages":[{"key":"Moon","title":"Moon","excerpt":"<span>Bright</span> moon"}]}`
			if key != "" {
				body, _ := io.ReadAll(r.Body)
				if r.URL.Host != "google.serper.dev" || r.Header.Get("X-API-KEY") != key || !strings.Contains(string(body), "Moon") {
					t.Error("unexpected Google request")
				}
				data = `{"organic":[{"title":"bad","snippet":"bad","link":"javascript:x"},{"title":"Moon","link":"https://example.test/moon","snippet":"Bright moon"}]}`
			} else if r.URL.Host != "en.wikipedia.org" || r.URL.Query().Get("q") != "Moon" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected Wikipedia request")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(data))}, nil
		})}}
		sources, err := p.search(t.Context(), "Moon")
		if err != nil || len(sources) != 1 || sources[0].Summary != "Bright moon" {
			t.Fatalf("bad sources: %v %v", sources, err)
		}
		_, err = New(nil, p).Create(t.Context(), 1, &pb.CreateJobRequest{Title: "Moon", Target: 5, Documents: []*pb.Document{{Name: "notes", Text: "private"}}, SearchProvider: p.searchName()})
		if !errors.Is(err, ErrInvalid) {
			t.Fatal("documents accepted with search")
		}
		_, err = New(nil, p).Create(t.Context(), 1, &pb.CreateJobRequest{Title: "Moon", Target: 5, SearchProvider: "changed"})
		if !errors.Is(err, ErrChanged) {
			t.Fatal("sent a topic to a different provider")
		}

	}
}

func TestJobLifecycle(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var uid int64
	if err := conn.QueryRowContext(ctx, `INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'agent@example.test','Agent') RETURNING id`, xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, "DELETE FROM users WHERE id=$1", uid)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			fmt.Fprint(w, `{"data":[{"id":"fake"}]}`)
			return
		}
		switch calls.Add(1) {
		case 1:
			fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"summary\":\"A fact\"}"}}]}`)
		case 2:
			http.Error(w, "private error body", 500)
		case 4:
			fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"title\":\"Test deck\",\"count\":2,\"reply\":\"Updating two cards.\"}"}}]}`)
		case 5:
			fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"cards\":[{\"front\":\"Third\",\"back\":\"C\",\"source\":1},{\"front\":\"Updated\",\"back\":\"New\",\"edit\":1,\"source\":1}]}"}}]}`)
		default:
			fmt.Fprint(w, `{"choices":[{"message":{"content":"{\"cards\":[{\"Front\":\"First\",\"Back\":\"A\"},{\"front\":\" first \",\"back\":\"duplicate\"},{\"front\":\"Second\",\"back\":\"B\"}]}"}}]}`)
		}
	}))
	defer server.Close()
	p := &Provider{model: "fake", endpoint: server.URL, client: server.Client()}
	s := New(conn, p)
	job, err := s.Create(ctx, uid, &pb.CreateJobRequest{Endpoint: p.endpoint, Model: p.model, Title: "Test deck", Target: 2, Documents: []*pb.Document{{Name: "example", Text: "example fact"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Get(ctx, -1, job.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign read")
	}
	if _, err = s.Cancel(ctx, -1, job.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign cancel")
	}
	if err = s.Delete(ctx, -1, job.Id); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign delete")
	}
	// Claim only this fixture, never another queued job in the database.
	claim := func() db.AgentJob {
		t.Helper()
		if _, err := conn.ExecContext(ctx, "UPDATE agent_jobs SET status='running', claim=$2 WHERE id=$1 AND status='queued'", job.Id, xid.New().String()); err != nil {
			t.Fatal(err)
		}
		row, err := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: job.Id, UserID: uid})
		if err != nil || row.Status != "running" {
			t.Fatal("cannot claim", err)
		}
		return row
	}
	step := func() *pb.Job {
		t.Helper()
		s.runStep(ctx, claim())
		result, err := s.Get(ctx, uid, job.Id)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if j := step(); j.Completed != 1 || len(j.Sources) != 1 {
		t.Fatal(j)
	}
	stale := claim()
	if _, err = s.Cancel(ctx, uid, job.Id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Retry(ctx, uid, job.Id); err != nil {
		t.Fatal(err)
	}
	if n, err := s.q.SaveAgentStep(ctx, db.SaveAgentStepParams{ID: job.Id, Claim: stale.Claim, Status: "ready", Work: stale.Work}); n != 0 || err != nil {
		t.Fatal("stale worker overwrote retry")
	}
	s = New(conn, p)
	if j := step(); j.Status != "failed" || j.Completed != 1 || strings.Contains(j.Error, "private") {
		t.Fatal(j)
	}
	if _, err = s.Retry(ctx, uid, job.Id); err != nil {
		t.Fatal(err)
	}
	j := step()
	if j.Status != "ready" || len(j.Cards) != 2 || calls.Load() != 3 {
		t.Fatal("bad checkpoint", j)
	}
	req := &pb.PublishJobRequest{Id: j.Id, Title: j.Title, Cards: []*pb.DraftCard{j.Cards[0], j.Cards[0]}}
	if _, err = s.Publish(ctx, uid, req); !errors.Is(err, ErrDraft) {
		t.Fatal(err)
	}
	checkCount(ctx, t, conn, uid, 0, 0)
	req.Cards = j.Cards
	if _, err = s.Publish(ctx, -1, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign publish")
	}
	result, err := s.Publish(ctx, uid, req)
	if err != nil {
		t.Fatal(err)
	}
	if again, err := s.Publish(ctx, uid, req); err != nil || again.DeckId != result.DeckId {
		t.Fatal("duplicate deck", err)
	}
	if err = s.Delete(ctx, uid, j.Id); err != nil {
		t.Fatal(err)
	}
	checkCount(ctx, t, conn, uid, 1, 2)
	docs, err := s.Documents(ctx, uid)
	if err != nil || len(docs.Documents) != 1 || !docs.Documents[0].Analyzed {
		t.Fatal("missing saved document", err)
	}
	docID := docs.Documents[0].Id
	doc, err := s.Document(ctx, uid, docID)
	if err != nil || doc.Text != "example fact" || len(doc.Summaries) != 1 || doc.Summaries[0].Summary != "A fact" {
		t.Fatal("document and summary", doc, err)
	}
	if _, err = s.Document(ctx, -1, docID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign document read")
	}
	if err = s.DeleteDocument(ctx, -1, docID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign document delete")
	}
	next := &pb.CreateJobRequest{Endpoint: p.endpoint, Model: p.model, Prompt: "Improve this deck", Destination: result.DeckId, Documents: []*pb.Document{{Id: docID}}}
	if _, err = s.Create(ctx, -1, next); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("foreign deck")
	}
	job, err = s.Create(ctx, uid, next)
	if err != nil || len(job.Sources) != 1 || job.Total != 1 {
		t.Fatal("did not reuse summaries", job, err)
	}
	if planned := step(); planned.Target != 2 || planned.Total != 2 {
		t.Fatal(planned)
	}
	proposal := step()
	if proposal.Status != "ready" || len(proposal.Cards) != 2 || proposal.Cards[1].NoteId == "" {
		t.Fatal(proposal)
	}
	edit := proposal.Cards[1]
	var cardID int64
	if err = conn.QueryRow("SELECT c.id FROM cards c JOIN notes n ON n.id=c.note_id WHERE n.public_id=$1", edit.NoteId).Scan(&cardID); err != nil {
		t.Fatal(err)
	}
	// An intervening edit must roll back even an earlier addition in the same approval.
	approve := &pb.PublishJobRequest{Id: proposal.Id, Title: proposal.Title, Cards: proposal.Cards}
	setBack := func(back string) {
		if _, err := conn.Exec("UPDATE notes SET fields=fields || jsonb_build_object('back',$1::text) WHERE public_id=$2", back, edit.NoteId); err != nil {
			t.Fatal(err)
		}
	}
	setBack("changed in another tab")
	if _, err = s.Publish(ctx, uid, approve); !errors.Is(err, ErrStale) {
		t.Fatal("stale edit", err)
	}
	checkCount(ctx, t, conn, uid, 1, 2)
	setBack(edit.OriginalBack)
	if saved, err := s.Publish(ctx, uid, approve); err != nil || saved.DeckId != result.DeckId {
		t.Fatal(saved, err)
	}
	checkCount(ctx, t, conn, uid, 1, 3)
	var answer string
	if err = conn.QueryRow("SELECT n.fields->>'back' FROM cards c JOIN notes n ON n.id=c.note_id WHERE c.id=$1", cardID).Scan(&answer); err != nil || answer != "New" {
		t.Fatal("card changed identity", err)
	}
	if err = s.DeleteDocument(ctx, uid, docID); err != nil {
		t.Fatal(err)
	}

}

func checkCount(ctx context.Context, t *testing.T, conn *sql.DB, uid int64, decks, cards int) {
	t.Helper()
	var d, c int
	err := conn.QueryRowContext(ctx, `SELECT count(distinct d.id),count(c.id) FROM decks d LEFT JOIN notes n ON d.id=n.deck_id LEFT JOIN cards c ON c.note_id=n.id WHERE d.user_id=$1`, uid).Scan(&d, &c)
	if err != nil || d != decks || c != cards {
		t.Fatalf("unexpected deck/card counts: %d %d %v", d, c, err)
	}
}

func TestLocalStart(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	dir := t.TempDir()
	t.Setenv("ORIN_AI_URL", server.URL+"/v1")
	t.Setenv("ORIN_AI_MODEL_FILE", dir+"/model.gguf")
	t.Setenv("ORIN_AI_KEY", "")
	t.Setenv("ORIN_AI_USERNAME", "")
	t.Setenv("PATH", dir)
	if err := os.WriteFile(dir+"/model.gguf", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/llama-server", []byte(`#!/bin/sh
echo "$1" >> "$2.starts"
exec /bin/sleep 1
`), 0700); err != nil {
		t.Fatal(err)
	}
	p, err := FromEnv(true)
	if err != nil {
		t.Fatal(err)
	}
	if m := p.Status(t.Context(), true); m.Status != "unauthorized" || m.CanStart {
		t.Fatal(m)
	}
	server.Close()
	if m := p.Status(t.Context(), false); !m.CanStart {
		t.Fatal(m)
	}
	for range 2 {
		if m := p.Status(t.Context(), true); m.Status != "starting" {
			t.Fatal(m)
		}
	}
	for range 100 {
		if data, err := os.ReadFile(p.file + ".starts"); err == nil && string(data) == "-m\n" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected one launch with the configured model")
}

func TestEmptySearchStillDrafts(t *testing.T) {
	p := &Provider{client: &http.Client{Transport: fakeSearch(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("q") != "Hebrew language" {
			t.Fatal("unexpected search query")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"pages":[]}`))}, nil
	})}}
	w := work{Search: "Wikipedia", Query: "Hebrew language"}
	if err := New(nil, p).advance(t.Context(), &db.AgentJob{Title: "private instructions"}, &w); err != nil || w.Notice == "" || w.next() != "Writing cards" {
		t.Fatal("search blocked drafting", err)
	}
}

func TestLiveCards(t *testing.T) {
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
	if err := conn.QueryRowContext(ctx, `INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'live@example.test','Live') RETURNING id`, xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.ExecContext(ctx, "DELETE FROM users WHERE id=$1", uid)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			fmt.Fprint(w, `{"data":[{"id":"fake"}]}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(body), `"stream":true`) {
			t.Error("missing stream flag")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, chunk := range []string{`{"cards":[{"front":"a","back":""},{"front":"He`, `llo","back":"שלום"},{"front":"bye"`} {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", chunk)
			w.(http.Flusher).Flush()
		}
		select {
		case <-release:
		case <-r.Context().Done():
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()
	p := &Provider{model: "fake", endpoint: server.URL, client: server.Client()}
	s := New(conn, p)
	job, err := s.Create(ctx, uid, &pb.CreateJobRequest{Endpoint: p.endpoint, Model: p.model, Title: "Stream", Target: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, "UPDATE agent_jobs SET status='running', claim=$2 WHERE id=$1", job.Id, xid.New().String()); err != nil {
		t.Fatal(err)
	}
	row, err := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: job.Id, UserID: uid})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { defer close(done); s.runStep(ctx, row) }()
	defer func() { close(release); <-done }()
	for deadline := time.Now().Add(4 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		current, err := s.Get(ctx, uid, job.Id)
		if err != nil || current.Status != "running" || time.Now().After(deadline) {
			t.Fatal("no live progress", current, err)
		}
		if len(current.Cards) == 0 {
			continue
		}
		if len(current.Cards) != 1 || current.Cards[0].Front != "Hello" || current.Cards[0].Back != "שלום" {
			t.Fatal("invalid preview", current)
		}
		if _, err := s.Publish(ctx, uid, &pb.PublishJobRequest{Id: job.Id, Title: job.Title, Cards: current.Cards}); !errors.Is(err, ErrDraft) {
			t.Fatal("published partial job", err)
		}
		checkCount(ctx, t, conn, uid, 0, 0)
		break
	}
	cancelled, err := s.Cancel(ctx, uid, job.Id)
	if err != nil || len(cancelled.Cards) != 1 {
		t.Fatal("lost preview on cancel", err)
	}
	if resumed, err := s.Retry(ctx, uid, job.Id); err != nil || len(resumed.Cards) != 1 {
		t.Fatal("lost preview on resume", err)
	}
}

func TestLanguageSides(t *testing.T) {
	for _, tc := range []struct{ front, back, cue, answer string }{
		{"My name is... → קוראים לי... (Korim li...)\nExample: קוראים לי דני", "Korim li...", "My name is...", "קוראים לי... (Korim li...)\nExample: קוראים לי דני"},
		{"I want → אני רוצה (Ani rotze - m) / אני רוצה (Ani rotza - f)", "Ani rotze / Ani rotza", "I want", "אני רוצה (Ani rotze - m) / אני רוצה (Ani rotza - f)"},
		{"Hello -> שלום", "Shalom", "Hello", "שלום\nShalom"},
		{"Hello → שלום", "שלום (Shalom)", "Hello", "שלום (Shalom)"},
		{"שלום", "Hello", "שלום", "Hello"},
		{"Good morning", "good   morning", "", ""},
	} {
		if front, back := languageSides(tc.front, tc.back); front != tc.cue || back != tc.answer {
			t.Errorf("%q became %q / %q", tc.front, front, back)
		}
	}
}

func TestApprovedPlan(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var uid int64
	if err = conn.QueryRow("INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'plan@example.test','Plan') RETURNING id", xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/models" {
			fmt.Fprint(w, `{"data":[{"id":"test"}]}`)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		msg := `{"title":"Europe","count":1,"outline":["Europe"]}`
		if strings.Contains(string(raw), "Answer from this passage") {
			if strings.Contains(string(raw), "Europe") {
				t.Error("unselected text sent")
			}
			msg = `{"answer":"Italy"}`
		}
		if strings.Contains(string(raw), "Inspect one study card") {
			msg = `{"reason":"Clarify","front":"Rome is the capital of {{c1::Italy}}.","back":"A city"}`
		}
		if strings.Contains(string(raw), "Extract the key facts") {
			msg = `{"summary":"Rome is in Italy"}`
		}
		if strings.Contains(string(raw), "Write exactly") {
			if !strings.Contains(string(raw), "Italian cities") || !strings.Contains(string(raw), "advanced") {
				t.Error("missing approved topic or level")
			}
			msg = `{"cards":[{"front":"Unmasked","back":"invalid"},{"front":"Rome is in {{c1::Italy}}.","back":"A capital city","source":1}]}`
		}
		fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, msg)
	}))
	defer server.Close()
	s := New(conn, &Provider{endpoint: server.URL, model: "test", client: server.Client()})
	j, err := s.Create(ctx, uid, &pb.CreateJobRequest{Endpoint: server.URL, Model: "test", PlanFirst: true, Cloze: true, Difficulty: "advanced", Prompt: "Cities", Documents: []*pb.Document{{Name: "Europe.pdf", Text: "Europe\fRome is in Italy."}}})
	if err != nil {
		t.Fatal(err)
	}
	step := func() {
		if _, e := conn.Exec("UPDATE agent_jobs SET status='running',claim=$2 WHERE id=$1 AND status='queued'", j.Id, xid.New().String()); e != nil {
			t.Fatal(e)
		}
		row, e := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: j.Id, UserID: uid})
		if e != nil || row.Status != "running" {
			t.Fatal(e, row.Status)
		}
		s.runStep(ctx, row)
		j, err = s.Get(ctx, uid, j.Id)
		if err != nil || j.Status == "failed" {
			t.Fatal(err, j)
		}
	}
	step()
	if j.Status != "planned" || len(j.Cards) != 0 || len(j.Sources) > 0 {
		t.Fatal(j)
	}
	req := &pb.ApprovePlanRequest{Id: j.Id, Outline: []string{"Italian cities"}}
	if _, err = s.ApprovePlan(ctx, -1, req); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	if _, err = s.ApprovePlan(ctx, uid, req); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ApprovePlan(ctx, uid, req); !errors.Is(err, ErrVersion) {
		t.Fatal(err)
	}
	step()
	step()
	if j.Status != "ready" || len(j.Cards) != 1 || !strings.Contains(j.Sources[0].Name, "p. 1–2") {
		t.Fatal(j)
	}
	docs, e := s.Documents(ctx, uid)
	if e != nil || len(docs.Documents) != 1 {
		t.Fatal(e)
	}
	ask := &pb.AskDocumentRequest{Id: docs.Documents[0].Id, Passage: "Rome is in Italy.", Question: "Where?", Model: "test", Endpoint: server.URL}
	if _, e = s.AskDocument(ctx, -1, ask); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
	if ans, e := s.AskDocument(ctx, uid, ask); e != nil || ans.Answer != "Italy" {
		t.Fatal(e)
	}
	ask.Passage = "Other text"
	if _, e = s.AskDocument(ctx, uid, ask); !errors.Is(e, ErrInvalid) {
		t.Fatal(e)
	}
	inspect := &pb.InspectCardRequest{JobId: j.Id, Number: 1, Front: j.Cards[0].Front, Back: j.Cards[0].Back, Endpoint: server.URL, Model: "test"}
	if _, e = s.InspectCard(ctx, -1, inspect); !errors.Is(e, sql.ErrNoRows) {
		t.Fatal(e)
	}
	if check, e := s.InspectCard(ctx, uid, inspect); e != nil || check.Back != "A city" {
		t.Fatal(e)
	}
	change := &pb.CardDecision{Number: 1, Approve: true, Front: j.Cards[0].Front, Back: j.Cards[0].Back}
	for _, action := range []string{"save", "edit", "undo"} {
		if action == "edit" {
			change.Back = "More context"
		}
		if action == "undo" {
			change.Approve = false
		}
		j, err = s.Review(ctx, uid, &pb.ReviewJobRequest{Id: j.Id, ReviewVersion: j.ReviewVersion, Changes: []*pb.CardDecision{change}})
		if err != nil {
			t.Fatal(action, err)
		}
		if action != "undo" {
			var source, tmpl string
			if err = conn.QueryRow("SELECT n.fields->>'source_excerpt', c.template FROM notes n JOIN cards c ON n.id=c.note_id WHERE n.public_id=$1", j.Cards[0].AppliedNoteId).Scan(&source, &tmpl); err != nil || source != "Europe\nRome is in Italy." || tmpl != "cloze_1" {
				t.Fatal(source, tmpl, err)
			}
		}
	}

	var queued *pb.Job
	for range 3 {
		queued, err = s.Create(ctx, uid, &pb.CreateJobRequest{Endpoint: server.URL, Model: "test", Prompt: "Cities"})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = s.Create(ctx, uid, &pb.CreateJobRequest{Endpoint: server.URL, Model: "test", Prompt: "Extra"}); !errors.Is(err, ErrQueue) {
		t.Fatal(err)
	}
	if _, err = s.Cancel(ctx, uid, queued.Id); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Retry(ctx, uid, queued.Id); err != nil {
		t.Fatal(err)
	}
}
