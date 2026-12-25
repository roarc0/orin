package agent

import (
	"database/sql"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
	"unicode"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/roarc/orin/backend/internal/notes"
	"github.com/rs/xid"
)

// Only synthetic accounts and fixed fixtures. Never claim jobs from the general queue.
func TestLiveGemma(t *testing.T) {
	if os.Getenv("ORIN_EVAL") != "1" {
		t.Skip("opt in with just evaluate")
	}
	ctx := t.Context()
	conn, err := sql.Open("pgx", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var uid int64
	if err = conn.QueryRow("INSERT INTO users(public_id,external_subject,email,display_name) VALUES($1,$1,'evaluation@example.test','Evaluation') RETURNING id", xid.New().String()).Scan(&uid); err != nil {
		t.Fatal(err)
	}
	defer conn.Exec("DELETE FROM users WHERE id=$1", uid)
	p := &Provider{endpoint: defaultEndpoint, model: defaultModel, local: true, client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	s := New(conn, p)
	// Paraphrased from OpenStax Astronomy 2e, §4.2, https://openstax.org/books/astronomy-2e/pages/4-2-the-seasons
	const seasons = "Earth's rotation axis tilts about 23.5 degrees away from the perpendicular to its orbit. This tilt causes the seasons. Around June the northern half of Earth leans toward the Sun. In December the southern half leans toward it. When a hemisphere tilts toward the Sun, its days are longer. Direct rays concentrate solar energy onto a smaller area. Slanting rays distribute that energy across more ground, reducing the heat per unit area. In spring and autumn sunlight is shared more evenly between hemispheres."
	// Exact reference matches are a lower bound. Review alternatives and examples in the log.
	reference := map[string]map[string]string{
		"phrases": {"good morning": "buongiorno", "good evening": "buonasera", "thank you": "grazie", "please": "per favore", "see you tomorrow": "a domani", "good night": "buonanotte"},
		"mixed":   {"hello": "שלום", "thank you": "תודה", "please": "בבקשה", "good morning": "בוקר טוב", "good night": "לילה טוב", "my name is": "שמי"},
	}
	for _, test := range []struct{ name, prompt, material string }{
		{"seasons", "Write six distinct question and answer cards in English from this lesson. Cover the cause of seasons, tilt angle, June, December, day length and the effect of ray angle.", seasons},
		{"phrases", "Make six English-to-Italian beginner cards for these exact cues: Good morning, Good evening, Thank you, Please, See you tomorrow, Good night. Use each once. Start each back with the Italian expression and put an example on a separate line.", ""},
		{"mixed", "Make six English-to-Hebrew cards for a beginner. Use each cue once: Hello, Thank you, Please, Good morning, Good night, My name is… . First line of the back in Hebrew, pronunciation and an example on separate lines. English cues only.", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			start := time.Now()
			req := &pb.CreateJobRequest{Endpoint: p.endpoint, Model: p.model, Prompt: test.prompt}
			if test.material != "" {
				req.Documents = []*pb.Document{{Name: "Seasons.txt", Text: test.material}}
			}
			j, e := s.Create(ctx, uid, req)
			if e != nil {
				t.Fatal(e)
			}
			for j.Status == "queued" {
				if _, e = conn.Exec("UPDATE agent_jobs SET status='running',claim=$2 WHERE id=$1 AND status='queued'", j.Id, xid.New().String()); e != nil {
					t.Fatal(e)
				}
				row, e := s.q.GetAgentJob(ctx, db.GetAgentJobParams{ID: j.Id, UserID: uid})
				if e != nil || row.Status != "running" {
					t.Fatal(e, row.Status)
				}
				s.runStep(ctx, row)
				j, e = s.Get(ctx, uid, j.Id)
				if e != nil {
					t.Fatal(e)
				}
			}
			seen := map[string]bool{}
			leaks, dupes, cited, matched := 0, 0, 0, 0
			for _, c := range j.Cards {
				cue := strings.TrimRight(normalize(c.Front), "… .!?")
				answer := normalize(strings.Split(c.Back, "\n")[0])
				if key := reference[test.name]; key != nil && !seen[cue] && key[cue] != "" && key[cue] == strings.TrimRight(answer, "… .!?") {
					matched++
				}
				if test.name == "mixed" {
					hasScript := func(text string) bool {
						return strings.IndexFunc(text, func(r rune) bool { return unicode.In(r, unicode.Hebrew) }) >= 0
					}
					if hasScript(cue) {
						leaks++
					}
					if !hasScript(answer) {
						t.Error("wrong answer script")
					}
				}
				if seen[cue] {
					dupes++
				}
				seen[cue] = true
				if answer != "" && strings.Contains(cue, answer) || strings.Contains(cue, "→") {
					leaks++
				}
				if c.Source > 0 {
					cited++
				}
				t.Logf("%s | %s", notes.Plain(c.Front), strings.ReplaceAll(notes.Plain(c.Back), "\n", " / "))
			}
			if key := reference[test.name]; key != nil {
				t.Logf("first-line reference matches=%d/%d", matched, len(key))
			}
			t.Logf("%s %.1fs cards=%d cited=%d repeated fronts=%d apparent leaks=%d", j.Status, time.Since(start).Seconds(), len(j.Cards), cited, dupes, leaks)
			if j.Status != "ready" || len(j.Cards) != 6 || dupes+leaks != 0 || test.material != "" && cited != len(j.Cards) {
				t.Errorf("review output: %s", j.Error)
			}
		})
	}
}
