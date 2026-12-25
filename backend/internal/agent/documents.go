package agent

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	pb "github.com/roarc/orin/api/go/agent/v1"
	db "github.com/roarc/orin/backend/internal/db/sqlc"
	"github.com/rs/xid"
)

func (s *Service) Documents(ctx context.Context, uid int64) (*pb.ListDocumentsResponse, error) {
	rows, err := s.q.ListDocuments(ctx, uid)
	if err != nil {
		return nil, err
	}
	out := &pb.ListDocumentsResponse{}
	for _, d := range rows {
		out.Documents = append(out.Documents, &pb.Document{Id: d.ID, Name: d.Name, Characters: d.Characters, Analyzed: d.Analyzed})
	}
	return out, nil
}

func (s *Service) Document(ctx context.Context, uid int64, id string) (*pb.Document, error) {
	d, err := s.q.GetDocument(ctx, db.GetDocumentParams{ID: id, UserID: uid})
	if err != nil {
		return nil, err
	}
	doc := &pb.Document{Id: d.ID, Name: d.Name, Text: d.Body}
	var summaries map[int]string
	if err = json.Unmarshal(d.Summaries, &summaries); err != nil {
		return nil, err
	}
	for i, part := range split(doc) {
		if text := summaries[i]; text != "" {
			doc.Summaries = append(doc.Summaries, &pb.Source{Name: part.Name, Passage: part.Text, Summary: text})
		}
	}
	return doc, nil
}

func (s *Service) DeleteDocument(ctx context.Context, uid int64, id string) error {
	n, err := s.q.DeleteDocument(ctx, db.DeleteDocumentParams{ID: id, UserID: uid})
	if err == nil && n == 0 {
		return sql.ErrNoRows
	}
	return err
}

func (w *work) attach(ctx context.Context, q *db.Queries, uid int64, docs []*pb.Document) error {
	total := 0
	seen := map[string]bool{}
	for _, doc := range docs {
		if doc == nil {
			return ErrInvalid
		}
		var cache map[int]string
		id := doc.Id
		if id != "" {
			if seen[id] {
				return ErrInvalid
			}
			seen[id] = true
			row, err := q.GetDocument(ctx, db.GetDocumentParams{ID: id, UserID: uid})
			if err != nil {
				return err
			}
			doc = &pb.Document{Name: row.Name, Text: row.Body}
			if err = json.Unmarshal(row.Summaries, &cache); err != nil {
				return err
			}
		} else {
			if clip(doc.Name, 120) == "" || strings.TrimSpace(doc.Text) == "" || strings.ContainsRune(doc.Text, 0) {
				return ErrInvalid
			}
			id = xid.New().String()
			if err := q.SaveDocument(ctx, db.SaveDocumentParams{ID: id, UserID: uid, Name: clip(doc.Name, 120), Body: doc.Text}); err != nil {
				return err
			}
		}
		total += utf8.RuneCountInString(doc.Text)
		if total > 240000 {
			return ErrInvalid
		}
		for i, part := range split(doc) {
			if text := cache[i]; text != "" {
				w.Sources = append(w.Sources, &pb.Source{Name: part.Name, Passage: part.Text, Summary: text})
			} else {
				part.Document = id
				part.Index = strconv.Itoa(i)
				w.Sections = append(w.Sections, part)
			}
		}
	}
	return nil
}
