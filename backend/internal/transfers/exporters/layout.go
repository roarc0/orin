package exporters

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"sort"
	"strings"

	"github.com/roarc/orin/backend/internal/notes"
)

func modelID(l notes.Layout) int64 {
	b, _ := json.Marshal(l)
	return basicModelID + 2 + int64(crc32.ChecksumIEEE(b))
}

func templateHTML(l notes.Layout, direction string) (string, string) {
	var cue, answer strings.Builder
	for _, f := range l.Fields {
		style := ""
		if f.Size > 0 {
			style += fmt.Sprintf("font-size:%dpx;", f.Size)
		}
		if f.Bold {
			style += "font-weight:bold;"
		}
		if f.Color != "" {
			style += "color:" + f.Color + ";"
		}
		if f.Align != "" {
			style += "text-align:" + f.Align + ";"
		}
		text := "<div style=\"" + style + "\">{{" + f.Label + "}}</div>"
		if direction == "listen" && f.Key == "back" && f.Lang != "" {
			cue.WriteString("{{tts " + strings.ReplaceAll(f.Lang, "-", "_") + ":" + f.Label + "}}")
			answer.WriteString(text)
		} else if direction == "front" && f.Cue || direction != "front" && f.Key == "back" {
			cue.WriteString(text)
		} else {
			answer.WriteString(text)
		}
	}
	return cue.String(), "{{FrontSide}}<hr id=answer>" + answer.String()
}

// Only field references are imported. Arbitrary template HTML and scripts never run.
func mappedFields(m ankiModel, raw string) (map[string]string, bool) {
	parts := strings.Split(raw, "\x1f")
	if len(parts) != len(m.Fields) || len(parts) < 2 || len(parts) > 24 {
		return nil, false
	}
	l, err := notes.ParseLayout(m.Layout)
	if err != nil || len(l.Fields) != len(parts) {
		if len(parts) == 2 && !m.Reverse && (m.Name == "Orin Basic" || m.Fields[0] == "Front" && m.Fields[1] == "Back") {
			return nil, false
		}
		l = notes.Layout{Name: m.Name, Reverse: m.Reverse}
		if l.Name == "" {
			l.Name = "Imported"
		}
		for i, name := range m.Fields {
			key := fmt.Sprintf("x%d", i)
			if i == 0 {
				key = "front"
			} else if i == 1 {
				key = "back"
			}
			l.Fields = append(l.Fields, notes.Field{Key: key, Label: name, Cue: i == 0})
		}
	}
	b, _ := json.Marshal(l)
	if _, err := notes.ParseLayout(string(b)); err != nil {
		return nil, false
	}
	out := map[string]string{"orin_layout": string(b)}
	for i, f := range l.Fields {
		out[f.Key] = sanitizeAnkiHTML(parts[i])
	}
	if out["front"] == "" || out["back"] == "" || ankiClozeRe.MatchString(out["front"]) {
		return nil, false
	}
	return out, true
}

// Older imports have named fields but no saved field order. Keep their extra values on export.
func exportLayout(n NoteExport) (notes.Layout, bool) {
	if n.CardType != "basic" {
		return notes.Layout{}, false
	}
	if l, e := notes.ParseLayout(n.Fields["orin_layout"]); e == nil {
		return l, true
	}
	if n.Fields["anki_model"] == "" && n.Fields["anki_guid"] == "" {
		return notes.Layout{}, false
	}
	var keys []string
	for k := range n.Fields {
		switch k {
		case "front", "back", "source", "source_url", "source_excerpt", "orin_layout", "anki_guid", "anki_tags", "anki_model":
			continue
		}
		if k == "field_1" && n.Fields[k] == n.Fields["front"] || k == "field_2" && n.Fields[k] == n.Fields["back"] {
			continue
		}
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return notes.Layout{}, false
	}
	sort.Strings(keys)
	l := notes.Layout{Name: "Imported", Fields: []notes.Field{{Key: "front", Label: "Front", Cue: true}, {Key: "back", Label: "Back"}}}
	for i, k := range keys {
		label := k
		if len(k) > 60 || strings.ContainsAny(k, "{}<>:\r\n") || strings.HasPrefix(k, "#") || strings.HasPrefix(k, "/") {
			label = fmt.Sprintf("Extra %d", i+1)
		}
		l.Fields = append(l.Fields, notes.Field{Key: k, Label: label})
	}
	return l, true
}
