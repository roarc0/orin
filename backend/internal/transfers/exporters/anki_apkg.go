package exporters

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/sha1"
	"database/sql"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
	"github.com/roarc/orin/backend/internal/notes"
	"modernc.org/sqlite"
)

// Anki declares unicase on the WITHOUT ROWID fields table. We only join and order by numeric keys.
func init() {
	sqlite.MustRegisterCollationUtf8("unicase", func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
}

var htmlBrRe = regexp.MustCompile(`(?i)<br\s*/?>|<\/div>|<\/p>`)
var htmlTagRe = regexp.MustCompile(`<audio controls src="[^"]*"></audio>|<[^>]*>`)
var htmlMultiNlRe = regexp.MustCompile(`\n{3,}`)
var ankiClozeRe = regexp.MustCompile(`\{\{c\d+::`)

const basicModelID = int64(1607392319000)

func ExportAnkiAPKG(input ExportInput) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "orin-anki-export-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir) //nolint:errcheck

	dbPath := filepath.Join(tmpDir, "collection.anki2")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close() //nolint:errcheck

	if err := createAnkiSchema(db); err != nil {
		return nil, err
	}
	if err := insertAnkiCollection(db, input); err != nil {
		return nil, err
	}
	media := mediaFiles{}
	if err := insertAnkiCards(db, input, media); err != nil {
		return nil, err
	}
	if err := db.Close(); err != nil {
		return nil, err
	}

	collection, err := os.ReadFile(dbPath)
	if err != nil {
		return nil, err
	}
	return zipAnkiPackage(collection, media)
}

func ImportAnkiAPKG(data []byte) (*ImportResult, error) {
	if len(data) > 64<<20 {
		return nil, fmt.Errorf("Anki package exceeds 64 MiB")
	}
	tmpDir, err := os.MkdirTemp("", "orin-anki-import-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir) //nolint:errcheck

	dbPath := filepath.Join(tmpDir, "collection.anki2")
	if err := unzipCollection(data, dbPath); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close() //nolint:errcheck

	resolve, err := mediaResolver(data)
	if err != nil {
		return nil, err
	}
	decks, err := readAnkiDecks(db)
	if err != nil {
		return nil, err
	}
	models, err := readAnkiModels(db)
	if err != nil {
		return nil, err
	}
	collectionCreatedDay, err := readAnkiCollectionCreatedDay(db)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`
SELECT n.id, n.guid, n.mid, n.tags, n.flds, c.did, c.odid, c.ord, c.queue, c.due, c.ivl, c.factor, c.reps, c.lapses
FROM notes n
LEFT JOIN cards c ON c.nid = n.id
ORDER BY n.id, c.ord`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byDeck := map[int64]*DeckExport{}
	noteByDeckAndID := map[string]*NoteExport{}
	for rows.Next() {
		var noteID int64
		var guid, tags, flds string
		var mid int64
		var did, odid, ord, queue, due, ivl, factor, reps, lapses sql.NullInt64
		if err := rows.Scan(&noteID, &guid, &mid, &tags, &flds, &did, &odid, &ord, &queue, &due, &ivl, &factor, &reps, &lapses); err != nil {
			return nil, err
		}
		deckID := resolveAnkiDeckID(did, odid, decks)
		deck := byDeck[deckID]
		if deck == nil {
			meta := decks[deckID]
			name := meta.Name
			if name == "" {
				name = "Imported Anki"
			}
			deck = &DeckExport{Name: name, Description: meta.Description}
			byDeck[deckID] = deck
		}

		noteKey := fmt.Sprintf("%d:%d", deckID, noteID)
		importedNote := noteByDeckAndID[noteKey]
		if importedNote == nil {
			model := models[mid]
			resolved := resolve(flds)
			fields := ankiFields(resolved, model.Fields)
			front, back := frontBackFromFields(fields, model.Fields)
			cardType := "basic"
			if ankiClozeRe.MatchString(front) {
				cardType = "cloze"
				fields["text"] = front
				if back != "" {
					fields["back"] = back
				}
			} else if mapped, ok := mappedFields(model, resolved); ok {
				fields = mapped
			} else {
				delete(fields, "orin_layout")
				fields["front"] = front
				fields["back"] = back
			}
			if guid != "" {
				fields["anki_guid"] = guid
			}
			if model.Name != "" {
				fields["anki_model"] = model.Name
			}
			parsedTags := parseAnkiTags(tags)
			if len(parsedTags) > 0 {
				fields["anki_tags"] = strings.Join(parsedTags, " ")
			}

			deck.Notes = append(deck.Notes, NoteExport{
				CardType: cardType,
				Fields:   fields,
				ID:       guid,
			})
			importedNote = &deck.Notes[len(deck.Notes)-1]
			noteByDeckAndID[noteKey] = importedNote
		}

		if did.Valid {
			importedNote.Cards = append(importedNote.Cards, CardExport{
				Template:     importedTemplate(ord, importedNote),
				DueAt:        ankiDueAt(queue, due, ivl, collectionCreatedDay),
				IntervalDays: ankiIntervalDays(ivl),
				EaseFactor:   ankiEaseFactor(factor),
				Repetitions:  ankiInt(reps),
				Lapses:       ankiInt(lapses),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := &ImportResult{}
	deckIDs := make([]int64, 0, len(byDeck))
	for id := range byDeck {
		deckIDs = append(deckIDs, id)
	}
	sort.Slice(deckIDs, func(i, j int) bool {
		return byDeck[deckIDs[i]].Name < byDeck[deckIDs[j]].Name
	})
	for _, id := range deckIDs {
		out.Decks = append(out.Decks, *byDeck[id])
	}
	return out, nil
}

func resolveAnkiDeckID(did, odid sql.NullInt64, decks map[int64]ankiDeck) int64 {
	if did.Valid {
		if _, ok := decks[did.Int64]; ok {
			return did.Int64
		}
	}
	if odid.Valid {
		if _, ok := decks[odid.Int64]; ok {
			return odid.Int64
		}
	}
	if did.Valid {
		return did.Int64
	}
	if odid.Valid {
		return odid.Int64
	}
	return 1
}

func ankiFields(flds string, names []string) map[string]string {
	parts := strings.Split(flds, "\x1f")
	fields := map[string]string{}
	for i, value := range parts {
		name := fmt.Sprintf("field_%d", i+1)
		if i < len(names) && strings.TrimSpace(names[i]) != "" {
			candidate := normalizeFieldName(names[i])
			if _, exists := fields[candidate]; candidate != "field" && !exists {
				name = candidate
			}
		}
		fields[name] = sanitizeAnkiHTML(value)
	}
	return fields
}

func sanitizeAnkiHTML(s string) string {
	s = htmlBrRe.ReplaceAllString(s, "\n")
	s = htmlTagRe.ReplaceAllStringFunc(s, func(tag string) string {
		if notes.FormatTag.FindString(tag) == tag {
			return tag
		}
		return ""
	})
	s = html.UnescapeString(s)
	s = htmlMultiNlRe.ReplaceAllString(s, "\n\n")
	return strings.TrimSpace(s)
}

func frontBackFromFields(fields map[string]string, names []string) (string, string) {
	front := firstNonEmpty(fields, "front", "question", "text")
	back := firstNonEmpty(fields, "back", "answer", "extra")
	if front == "" && len(names) > 0 {
		front = fields[normalizeFieldName(names[0])]
	}
	if back == "" && len(names) > 1 {
		back = fields[normalizeFieldName(names[1])]
	}
	if front == "" {
		front = fields["field_1"]
	}
	if back == "" {
		back = fields["field_2"]
	}
	return front, back
}

func firstNonEmpty(fields map[string]string, keys ...string) string {
	for _, key := range keys {
		if value := fields[key]; value != "" {
			return value
		}
	}
	return ""
}

func normalizeFieldName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		if r == '-' || r == '_' || r == ' ' {
			return '_'
		}
		return -1
	}, name)
	name = strings.Trim(name, "_")
	if name == "" {
		return "field"
	}
	return name
}

func parseAnkiTags(tags string) []string {
	return strings.Fields(strings.TrimSpace(tags))
}

func importedTemplate(ord sql.NullInt64, n *NoteExport) string {
	if l, e := notes.ParseLayout(n.Fields["orin_layout"]); e == nil && ord.Valid && ord.Int64 >= 0 && ord.Int64 < int64(len(l.Cards())) {
		return l.Cards()[ord.Int64]
	}
	return ankiTemplateName(ord, n.CardType)
}

func ankiTemplateName(ord sql.NullInt64, kind string) string {
	if kind == "cloze" {
		return fmt.Sprintf("cloze_%d", ord.Int64+1)
	}
	if !ord.Valid {
		return "front"
	}
	if ord.Int64 == 0 {
		return "front"
	}
	return fmt.Sprintf("card_%d", ord.Int64+1)
}

func ankiDueAt(queue, due, ivl sql.NullInt64, collectionCreatedDay int64) time.Time {
	now := time.Now()
	if due.Valid && due.Int64 > 1_000_000_000 {
		return time.Unix(due.Int64, 0)
	}
	if due.Valid && collectionCreatedDay > 0 && queue.Valid && (queue.Int64 == 2 || queue.Int64 == 3) {
		return time.Unix((collectionCreatedDay+due.Int64)*86400, 0)
	}
	if ivl.Valid && ivl.Int64 > 0 {
		return now.Add(time.Duration(ivl.Int64) * 24 * time.Hour)
	}
	return now
}

func ankiIntervalDays(ivl sql.NullInt64) float64 {
	if !ivl.Valid || ivl.Int64 < 1 {
		return 1
	}
	return float64(ivl.Int64)
}

func ankiEaseFactor(factor sql.NullInt64) float64 {
	if !factor.Valid || factor.Int64 <= 0 {
		return 2.5
	}
	return float64(factor.Int64) / 1000
}

func ankiInt(value sql.NullInt64) int {
	if !value.Valid {
		return 0
	}
	return int(value.Int64)
}

func createAnkiSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE col (
			id integer primary key,
			crt integer not null,
			mod integer not null,
			scm integer not null,
			ver integer not null,
			dty integer not null,
			usn integer not null,
			ls integer not null,
			conf text not null,
			models text not null,
			decks text not null,
			dconf text not null,
			tags text not null
		)`,
		`CREATE TABLE notes (
			id integer primary key,
			guid text not null,
			mid integer not null,
			mod integer not null,
			usn integer not null,
			tags text not null,
			flds text not null,
			sfld text not null,
			csum integer not null,
			flags integer not null,
			data text not null
		)`,
		`CREATE TABLE cards (
			id integer primary key,
			nid integer not null,
			did integer not null,
			ord integer not null,
			mod integer not null,
			usn integer not null,
			type integer not null,
			queue integer not null,
			due integer not null,
			ivl integer not null,
			factor integer not null,
			reps integer not null,
			lapses integer not null,
			left integer not null,
			odue integer not null,
			odid integer not null,
			flags integer not null,
			data text not null
		)`,
		`CREATE TABLE revlog (
			id integer primary key,
			cid integer not null,
			usn integer not null,
			ease integer not null,
			ivl integer not null,
			lastIvl integer not null,
			factor integer not null,
			time integer not null,
			type integer not null
		)`,
		`CREATE TABLE graves (
			usn integer not null,
			oid integer not null,
			type integer not null
		)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func insertAnkiCollection(db *sql.DB, input ExportInput) error {
	now := time.Now().Unix()
	field := func(name string, ord int) map[string]any {
		return map[string]any{"name": name, "ord": ord, "font": "Arial", "size": 20, "rtl": false, "sticky": false}
	}
	model := func(id int64, kind int, name, front, back, q, a string) map[string]any {
		return map[string]any{"id": id, "name": name, "type": kind, "mod": now, "usn": -1, "sortf": 0, "did": 1, "latexPre": "", "latexPost": "", "req": []any{},
			"css":   ".card { font-family: sans-serif; font-size: 22px; text-align:center } img { max-width:100% } table { margin:auto; border-collapse:collapse } td,th { padding:.35em; border:1px solid } ul,ol { text-align:start } .cloze { font-weight:bold; color:#3975ce }",
			"flds":  []map[string]any{field(front, 0), field(back, 1)},
			"tmpls": []map[string]any{{"name": "Card 1", "ord": 0, "qfmt": q, "afmt": a, "bqfmt": "", "bafmt": ""}}}
	}
	modelsByID := map[string]any{
		strconv.FormatInt(basicModelID, 10):   model(basicModelID, 0, "Orin Basic", "Front", "Back", "{{Front}}", "{{FrontSide}}<hr id=answer>{{Back}}"),
		strconv.FormatInt(basicModelID+1, 10): model(basicModelID+1, 1, "Orin Cloze", "Text", "Extra", "{{cloze:Text}}", "{{cloze:Text}}<br>{{Extra}}"),
	}
	for _, deck := range input.Decks {
		for _, n := range deck.Notes {
			layout, ok := exportLayout(n)
			if !ok {
				continue
			}
			id := modelID(layout)
			key := strconv.FormatInt(id, 10)
			if _, found := modelsByID[key]; found {
				continue
			}
			m := model(id, 0, layout.Name, "", "", "", "")
			var fs, ts []map[string]any
			for i, f := range layout.Fields {
				fs = append(fs, field(f.Label, i))
			}
			for i, d := range layout.Cards() {
				q, a := templateHTML(layout, d)
				ts = append(ts, map[string]any{"name": d, "ord": i, "qfmt": q, "afmt": a, "bqfmt": "", "bafmt": ""})
			}
			m["flds"], m["tmpls"], m["orin"] = fs, ts, layout
			modelsByID[key] = m
		}
	}
	models, err := json.Marshal(modelsByID)
	if err != nil {
		return err
	}
	decks, err := json.Marshal(ankiDecks(input))
	if err != nil {
		return err
	}
	dconf, _ := json.Marshal(map[string]any{"1": map[string]any{
		"id": 1, "mod": now, "name": "Default", "usn": -1, "maxTaken": 60, "autoplay": true, "timer": 0, "replayq": true, "dyn": false,
		"new":   map[string]any{"bury": false, "delays": []int{1, 10}, "initialFactor": 2500, "ints": []int{1, 4, 0}, "order": 1, "perDay": 20},
		"rev":   map[string]any{"bury": false, "ease4": 1.3, "ivlFct": 1, "maxIvl": 36500, "perDay": 200, "hardFactor": 1.2},
		"lapse": map[string]any{"delays": []int{10}, "leechAction": 1, "leechFails": 8, "minInt": 1, "mult": 0},
	}})
	conf, _ := json.Marshal(map[string]any{})
	tags, _ := json.Marshal(map[string]any{})
	_, err = db.Exec(`INSERT INTO col VALUES (1, ?, ?, ?, 11, 0, 0, 0, ?, ?, ?, ?, ?)`,
		now-now%86400, now, now, string(conf), string(models), string(decks), string(dconf), string(tags))
	return err
}

func ankiHTML(text string) string {
	var out strings.Builder
	start := 0
	for _, loc := range notes.FormatTag.FindAllStringIndex(text, -1) {
		out.WriteString(html.EscapeString(text[start:loc[0]]))
		out.WriteString(text[loc[0]:loc[1]])
		start = loc[1]
	}
	out.WriteString(html.EscapeString(text[start:]))
	return strings.NewReplacer("\n", "<br>", "\x1f", " ").Replace(out.String())
}

func insertAnkiCards(db *sql.DB, input ExportInput, media mediaFiles) error {
	now := time.Now().Unix()
	for deckIndex, deck := range input.Decks {
		for _, note := range deck.Notes {
			noteID := ankiIntID()
			front, back := frontBackFromFields(note.Fields, nil)
			mid := basicModelID
			ordinals := []int{0}
			if notes.CardType(note.CardType, note.Fields) == "cloze" || ankiClozeRe.MatchString(front) {
				mid++
				if note.Fields["text"] != "" {
					front = note.Fields["text"]
				}
				ordinals = nil
				for _, template := range notes.GenerateCardTemplates("cloze", map[string]string{"text": front}) {
					n, err := strconv.Atoi(strings.TrimPrefix(template, "cloze_"))
					if err != nil || n < 1 || n > 65535 {
						return fmt.Errorf("invalid cloze number")
					}
					ordinals = append(ordinals, n-1)
				}
			}
			var flds string
			if layout, ok := exportLayout(note); ok && mid == basicModelID {
				mid = modelID(layout)
				var parts []string
				for _, f := range layout.Fields {
					parts = append(parts, media.packageField(strings.ReplaceAll(note.Fields[f.Key], "\x1f", " ")))
				}
				flds = strings.Join(parts, "\x1f")
				ordinals = nil
				for i := range layout.Cards() {
					ordinals = append(ordinals, i)
				}
			} else {
				flds = joinAnkiFields(media.packageField(front), media.packageField(back))
			}
			guid := fmt.Sprintf("orin-%08x", crc32.ChecksumIEEE([]byte(note.ID+flds)))
			plain := notes.Plain(front)
			if _, err := db.Exec(`INSERT INTO notes VALUES (?, ?, ?, ?, -1, ?, ?, ?, ?, 0, '')`, noteID, guid, mid, now, note.Fields["anki_tags"], flds, plain, ankiChecksum(plain)); err != nil {
				return err
			}
			for _, ord := range ordinals {
				if _, err := db.Exec(`INSERT INTO cards VALUES (?, ?, ?, ?, ?, -1, 0, 0, 0, 0, 2500, 0, 0, 0, 0, 0, 0, '')`, ankiIntID(), noteID, deckIndex+1, ord, now); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func ankiDecks(input ExportInput) map[string]any {
	decks := map[string]any{}
	if len(input.Decks) == 0 {
		input.Decks = []DeckExport{{Name: "Default"}}
	}
	for i, deck := range input.Decks {
		id := i + 1
		name := deck.Name
		if name == "" {
			name = "Orin Deck"
		}
		decks[strconv.Itoa(id)] = map[string]any{
			"id": id, "name": name, "desc": deck.Description, "mod": time.Now().Unix(), "usn": -1, "dyn": 0, "conf": 1, "collapsed": false, "extendNew": 0, "extendRev": 0, "lrnToday": [2]int{}, "newToday": [2]int{}, "revToday": [2]int{}, "timeToday": [2]int{},
		}
	}
	return decks
}

func zipAnkiPackage(collection []byte, media mediaFiles) ([]byte, error) {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	files := map[string][]byte{"collection.anki2": collection}
	manifest := map[string]string{}
	for name, data := range media {
		id := strconv.Itoa(len(manifest))
		files[id] = data
		manifest[id] = name
	}
	raw, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	files["media"] = raw
	for name, data := range files {
		f, err := zw.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := f.Write(data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

func unzipCollection(data []byte, outPath string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}

	if len(reader.File) > 50000 {
		return fmt.Errorf("too many Anki archive entries")
	}
	seen := map[string]bool{}
	for _, f := range reader.File {
		if !filepath.IsLocal(f.Name) || strings.ContainsAny(f.Name, "\\:\x00") || seen[f.Name] || f.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("invalid Anki archive entry")
		}
		seen[f.Name] = true
	}
	var bestFile *zip.File
	var bestName string

	for _, file := range reader.File {
		if file.Name == "collection.anki21b" {
			bestFile = file
			bestName = file.Name
			break
		} else if file.Name == "collection.anki21" && bestName != "collection.anki21b" {
			bestFile = file
			bestName = file.Name
		} else if file.Name == "collection.anki2" && bestName == "" {
			bestFile = file
			bestName = file.Name
		}
	}

	if bestFile == nil {
		return fmt.Errorf("collection database not found in apkg")
	}

	rc, err := bestFile.Open()
	if err != nil {
		return err
	}
	defer rc.Close() //nolint:errcheck

	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer out.Close() //nolint:errcheck

	if bestName == "collection.anki21b" {
		decoder, err := zstd.NewReader(rc, zstd.WithDecoderMaxMemory(128<<20))
		if err != nil {
			return err
		}
		defer decoder.Close()
		return copyCollection(out, decoder)
	}

	return copyCollection(out, rc)
}

func copyCollection(out io.Writer, in io.Reader) error {
	const limit = 256 << 20
	n, err := io.Copy(out, io.LimitReader(in, limit+1))
	if n > limit {
		return fmt.Errorf("Anki collection exceeds 256 MiB")
	}
	return err
}

type ankiDeck struct {
	Name        string `json:"name"`
	Description string `json:"desc"`
}

func readAnkiDecks(db *sql.DB) (map[int64]ankiDeck, error) {
	var raw sql.NullString
	var modern bool
	if err := db.QueryRow(`SELECT decks, EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='decks') FROM col LIMIT 1`).Scan(&raw, &modern); err != nil {
		return nil, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		if !modern {
			return map[int64]ankiDeck{}, nil
		}
		rows, err := db.Query("SELECT id,name FROM decks")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		result := map[int64]ankiDeck{}
		for rows.Next() {
			var id int64
			var name string
			if err = rows.Scan(&id, &name); err != nil {
				return nil, err
			}
			result[id] = ankiDeck{Name: strings.ReplaceAll(name, "\x1f", "::")}
		}
		return result, rows.Err()
	}
	var parsed map[string]ankiDeck
	if err := json.Unmarshal([]byte(raw.String), &parsed); err != nil {
		return nil, fmt.Errorf("unmarshal anki decks: %w (raw: %q)", err, raw.String)
	}
	out := map[int64]ankiDeck{}
	for id, deck := range parsed {
		intID, err := strconv.ParseInt(id, 10, 64)
		if err == nil {
			out[intID] = deck
		}
	}
	return out, nil
}

type ankiModel struct {
	Layout  string
	Reverse bool
	Name    string
	Fields  []string
}

func readAnkiModels(db *sql.DB) (map[int64]ankiModel, error) {
	var raw sql.NullString
	var modern bool
	if err := db.QueryRow(`SELECT models, EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name='notetypes') FROM col LIMIT 1`).Scan(&raw, &modern); err != nil {
		return nil, err
	}
	if !raw.Valid || strings.TrimSpace(raw.String) == "" {
		if !modern {
			return map[int64]ankiModel{}, nil
		}
		rows, err := db.Query("SELECT t.id,t.name,f.name FROM notetypes t JOIN fields f ON t.id=f.ntid ORDER BY t.id,f.ord")
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		result := map[int64]ankiModel{}
		for rows.Next() {
			var id int64
			var name, field string
			if err = rows.Scan(&id, &name, &field); err != nil {
				return nil, err
			}
			model := result[id]
			model.Name = name
			model.Fields = append(model.Fields, field)
			result[id] = model
		}
		return result, rows.Err()
	}
	var parsed map[string]struct {
		Name      string          `json:"name"`
		Layout    json.RawMessage `json:"orin"`
		Templates []struct {
			Q string `json:"qfmt"`
		} `json:"tmpls"`
		Fields []struct {
			Name string `json:"name"`
			Ord  int    `json:"ord"`
		} `json:"flds"`
	}
	if err := json.Unmarshal([]byte(raw.String), &parsed); err != nil {
		return nil, fmt.Errorf("unmarshal anki models: %w (raw: %q)", err, raw.String)
	}
	out := map[int64]ankiModel{}
	for id, model := range parsed {
		intID, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			continue
		}
		fields := make([]string, len(model.Fields))
		for _, field := range model.Fields {
			if field.Ord >= 0 && field.Ord < len(fields) {
				fields[field.Ord] = field.Name
			}
		}
		reverse := len(fields) >= 2 && len(model.Templates) == 2 && strings.TrimSpace(model.Templates[0].Q) == "{{"+fields[0]+"}}" && strings.TrimSpace(model.Templates[1].Q) == "{{"+fields[1]+"}}"
		out[intID] = ankiModel{Name: model.Name, Fields: fields, Layout: string(model.Layout), Reverse: reverse}
	}
	return out, nil
}

func readAnkiCollectionCreatedDay(db *sql.DB) (int64, error) {
	var createdDay sql.NullInt64
	if err := db.QueryRow(`SELECT crt FROM col LIMIT 1`).Scan(&createdDay); err != nil {
		return 0, err
	}
	if !createdDay.Valid {
		return 0, nil
	}
	// Anki stores the creation timestamp in seconds. Older Orin exports used days.
	if createdDay.Int64 >= 86400 {
		return createdDay.Int64 / 86400, nil
	}
	return createdDay.Int64, nil
}

func joinAnkiFields(front, back string) string {
	return strings.Join([]string{front, back}, "\x1f")
}

func ankiChecksum(s string) int64 {
	sum := sha1.Sum([]byte(s))
	first := hex.EncodeToString(sum[:])[:8]
	n, _ := strconv.ParseInt(first, 16, 64)
	return n
}

func ankiIntID() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err == nil {
		return int64(binary.LittleEndian.Uint64(b[:]) & 0x7fffffffffffffff)
	}
	return time.Now().UnixNano()
}
