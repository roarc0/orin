package notes

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"
)

type Field struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Cue   bool   `json:"cue,omitempty"`
	Bold  bool   `json:"bold,omitempty"`
	Size  int    `json:"size,omitempty"`
	Color string `json:"color,omitempty"`
	Align string `json:"align,omitempty"`
	Lang  string `json:"lang,omitempty"`
}

type Layout struct {
	Name    string  `json:"name"`
	Fields  []Field `json:"fields"`
	Reverse bool    `json:"reverse,omitempty"`
	Listen  bool    `json:"listen,omitempty"`
}

var ErrLayout = errors.New("invalid note template")
var fieldKey = regexp.MustCompile("^(front|back|x[0-9]{1,3})$")
var fieldColor = regexp.MustCompile("^#[a-fA-F0-9]{6}$")
var fieldLang = regexp.MustCompile("^[A-Za-z]{2,3}(-[A-Za-z0-9]{2,8})*$")

// Layouts travel with notes. Never execute imported templates or accept raw CSS.
func ParseLayout(raw string) (Layout, error) {
	var l Layout
	if len(raw) > 16384 || json.Unmarshal([]byte(raw), &l) != nil || strings.TrimSpace(l.Name) == "" || len(l.Name) > 160 || len(l.Fields) < 2 || len(l.Fields) > 24 {
		return Layout{}, ErrLayout
	}
	keys := map[string]bool{}
	labels := map[string]bool{"frontside": true}
	for _, f := range l.Fields {
		label := strings.ToLower(strings.TrimSpace(f.Label))
		if keys[f.Key] || !fieldKey.MatchString(f.Key) || labels[label] || label == "" || strings.ContainsAny(label[:1], "#/^!") || len(f.Label) > 120 || strings.ContainsAny(label, "{}<>:\r\n\x00") || (f.Key == "front" && !f.Cue) || (f.Key == "back" && f.Cue) ||
			f.Size != 0 && (f.Size < 12 || f.Size > 48) || f.Color != "" && !fieldColor.MatchString(f.Color) || f.Align != "" && f.Align != "center" && f.Align != "start" && f.Align != "end" || f.Lang != "" && (len(f.Lang) > 32 || !fieldLang.MatchString(f.Lang)) {
			return Layout{}, ErrLayout
		}
		keys[f.Key] = true
		labels[label] = true
	}
	if !keys["front"] || !keys["back"] {
		return Layout{}, ErrLayout
	}
	return l, nil
}

func (l Layout) Cards() []string {
	out := []string{"front"}
	if l.Reverse {
		out = append(out, "reverse")
	}
	if l.Listen {
		out = append(out, "listen")
	}
	return out
}
