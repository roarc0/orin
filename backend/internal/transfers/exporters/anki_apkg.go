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
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const basicModelID = int64(1607392319000)

type ImportResult struct {
	Decks []ImportedDeck
}

type ImportedDeck struct {
	Name  string
	Notes []ImportedNote
}

type ImportedNote struct {
	Fields map[string]string
}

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
	if err := insertAnkiCards(db, input); err != nil {
		return nil, err
	}
	if err := db.Close(); err != nil {
		return nil, err
	}

	collection, err := os.ReadFile(dbPath)
	if err != nil {
		return nil, err
	}
	return zipAnkiPackage(collection)
}

func ImportAnkiAPKG(data []byte) (*ImportResult, error) {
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

	deckNames, err := readAnkiDeckNames(db)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(`
SELECT n.id, n.flds, MIN(c.did) AS did
FROM notes n
LEFT JOIN cards c ON c.nid = n.id
GROUP BY n.id, n.flds
ORDER BY n.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	byDeck := map[int64]*ImportedDeck{}
	for rows.Next() {
		var noteID int64
		var flds string
		var did sql.NullInt64
		if err := rows.Scan(&noteID, &flds, &did); err != nil {
			return nil, err
		}
		deckID := did.Int64
		if !did.Valid {
			deckID = 1
		}
		deck := byDeck[deckID]
		if deck == nil {
			name := deckNames[deckID]
			if name == "" {
				name = "Imported Anki"
			}
			deck = &ImportedDeck{Name: name}
			byDeck[deckID] = deck
		}
		front, back := splitAnkiFields(flds)
		deck.Notes = append(deck.Notes, ImportedNote{
			Fields: map[string]string{"front": front, "back": back},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := &ImportResult{}
	for _, deck := range byDeck {
		out.Decks = append(out.Decks, *deck)
	}
	return out, nil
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
	models, err := json.Marshal(map[string]any{
		strconv.FormatInt(basicModelID, 10): map[string]any{
			"id":    basicModelID,
			"name":  "Orin Basic",
			"type":  0,
			"mod":   now,
			"usn":   -1,
			"sortf": 0,
			"did":   1,
			"flds": []map[string]any{
				{"name": "Front", "ord": 0},
				{"name": "Back", "ord": 1},
			},
			"tmpls": []map[string]any{
				{"name": "Card 1", "ord": 0, "qfmt": "{{Front}}", "afmt": "{{FrontSide}}<hr id=answer>{{Back}}"},
			},
		},
	})
	if err != nil {
		return err
	}
	decks, err := json.Marshal(ankiDecks(input))
	if err != nil {
		return err
	}
	dconf, _ := json.Marshal(map[string]any{"1": map[string]any{"id": 1, "name": "Default"}})
	conf, _ := json.Marshal(map[string]any{})
	tags, _ := json.Marshal(map[string]any{})
	_, err = db.Exec(`INSERT INTO col VALUES (1, ?, ?, ?, 11, 0, 0, 0, ?, ?, ?, ?, ?)`,
		now/86400, now, now, string(conf), string(models), string(decks), string(dconf), string(tags))
	return err
}

func insertAnkiCards(db *sql.DB, input ExportInput) error {
	now := time.Now().Unix()
	for deckIndex, deck := range input.Decks {
		did := int64(deckIndex + 1)
		for _, note := range deck.Notes {
			noteID := ankiIntID()
			cardID := ankiIntID()
			front := note.Fields["front"]
			if front == "" {
				front = note.Fields["text"]
			}
			back := note.Fields["back"]
			flds := joinAnkiFields(front, back)
			guid := fmt.Sprintf("orin-%08x", crc32.ChecksumIEEE([]byte(note.ID+flds)))
			if _, err := db.Exec(
				`INSERT INTO notes VALUES (?, ?, ?, ?, -1, '', ?, ?, ?, 0, '')`,
				noteID, guid, basicModelID, now, flds, front, ankiChecksum(front),
			); err != nil {
				return err
			}
			if _, err := db.Exec(
				`INSERT INTO cards VALUES (?, ?, ?, 0, ?, -1, 0, 0, 0, 0, 2500, 0, 0, 0, 0, 0, 0, '')`,
				cardID, noteID, did, now,
			); err != nil {
				return err
			}
			noteID++
			cardID++
		}
	}
	return nil
}

func ankiDecks(input ExportInput) map[string]any {
	decks := map[string]any{}
	if len(input.Decks) == 0 {
		decks["1"] = map[string]any{"id": 1, "name": "Default", "mod": time.Now().Unix(), "usn": -1}
		return decks
	}
	for i, deck := range input.Decks {
		id := i + 1
		name := deck.Name
		if name == "" {
			name = "Orin Deck"
		}
		decks[strconv.Itoa(id)] = map[string]any{
			"id": id, "name": name, "desc": deck.Description, "mod": time.Now().Unix(), "usn": -1,
		}
	}
	return decks
}

func zipAnkiPackage(collection []byte) ([]byte, error) {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	files := map[string][]byte{
		"collection.anki2": collection,
		"media":            []byte("{}"),
	}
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
	for _, file := range reader.File {
		if file.Name != "collection.anki2" {
			continue
		}
		rc, err := file.Open()
		if err != nil {
			return err
		}
		defer rc.Close() //nolint:errcheck
		out, err := os.Create(outPath)
		if err != nil {
			return err
		}
		defer out.Close() //nolint:errcheck
		_, err = io.Copy(out, rc)
		return err
	}
	return fmt.Errorf("collection.anki2 not found")
}

func readAnkiDeckNames(db *sql.DB) (map[int64]string, error) {
	var raw string
	if err := db.QueryRow(`SELECT decks FROM col LIMIT 1`).Scan(&raw); err != nil {
		return nil, err
	}
	var parsed map[string]struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
		return nil, err
	}
	out := map[int64]string{}
	for id, deck := range parsed {
		intID, err := strconv.ParseInt(id, 10, 64)
		if err == nil {
			out[intID] = deck.Name
		}
	}
	return out, nil
}

func joinAnkiFields(front, back string) string {
	return strings.Join([]string{front, back}, "\x1f")
}

func splitAnkiFields(flds string) (string, string) {
	parts := strings.Split(flds, "\x1f")
	front := ""
	back := ""
	if len(parts) > 0 {
		front = parts[0]
	}
	if len(parts) > 1 {
		back = parts[1]
	}
	return front, back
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
