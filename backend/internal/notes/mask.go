package notes

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"strings"

	pb "github.com/roarc/orin/api/go/note/v1"
)

var ErrMask = errors.New("Choose a JPEG up to 1200 pixels across and 1–12 distinct masks inside the image.")

func imageField(data []byte) string {
	return `<img src="data:image/jpeg;base64,` + base64.StdEncoding.EncodeToString(data) + `">`
}

// Render the mask into a separate image so neither plain HTML nor Anki can expose a hidden label.
func (s *Service) Mask(ctx context.Context, uid int64, req *pb.MaskNotesRequest) (*pb.MaskNotesResponse, error) {
	if len(req.Jpeg) > 225000 || len(req.Masks) < 1 || len(req.Masks) > 12 || len(req.Prompt) > 500 || strings.ContainsAny(req.Prompt, "<\x00") || strings.Contains(req.Prompt, "{{c") {
		return nil, ErrMask
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(req.Jpeg))
	if err != nil || cfg.Width > 1200 || cfg.Height > 1200 {
		return nil, ErrMask
	}
	src, err := jpeg.Decode(bytes.NewReader(req.Jpeg))
	if err != nil {
		return nil, ErrMask
	}
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		prompt = "Identify the hidden area."
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var deck int64
	if err = tx.QueryRowContext(ctx, "SELECT id FROM decks WHERE public_id=$1 AND user_id=$2 AND NOT archived AND NOT in_trash FOR UPDATE", req.DeckId, uid).Scan(&deck); err != nil {
		return nil, err
	}
	q := s.q.WithTx(tx)
	out := &pb.MaskNotesResponse{}
	original := imageField(req.Jpeg)
	bounds := src.Bounds()
	canvas := image.NewRGBA(bounds)
	fill := image.NewUniform(color.RGBA{R: 46, G: 78, B: 174, A: 255})
	seen := map[image.Rectangle]bool{}
	for _, m := range req.Masks {
		if m == nil || len(m.Label) > 500 || strings.ContainsAny(m.Label, "<\x00") {
			return nil, ErrMask
		}
		box := image.Rectangle{Min: image.Pt(int(m.Left), int(m.Top)), Max: image.Pt(int(m.Right), int(m.Bottom))}
		if box.Empty() || !box.In(bounds) || seen[box] {
			return nil, ErrMask
		}
		seen[box] = true
		draw.Draw(canvas, bounds, src, image.Point{}, draw.Src)
		draw.Draw(canvas, box, fill, image.Point{}, draw.Src)
		var buf bytes.Buffer
		if err = jpeg.Encode(&buf, canvas, &jpeg.Options{Quality: 86}); err != nil {
			return nil, err
		}
		front := prompt + "\n" + imageField(buf.Bytes())
		var exists bool
		if err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM notes WHERE deck_id=$1 AND NOT trashed AND fields->>'front'=$2)", deck, front).Scan(&exists); err != nil {
			return nil, err
		}
		if exists {
			continue
		}
		back := strings.TrimSpace(strings.TrimSpace(m.Label) + "\n" + original)
		if _, err = CreateNoteTx(ctx, q, uid, req.DeckId, "basic0000000000000000001", map[string]string{"front": front, "back": back}); err != nil {
			return nil, err
		}
		out.Saved++
	}
	return out, tx.Commit()
}
