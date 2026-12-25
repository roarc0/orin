package notes

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var clozeRe = regexp.MustCompile(`\{\{c(\d+)::`)

// Older Anki imports kept unnamed model fields and generic card ordinals.
// Resolve these on read so existing schedules and review IDs stay intact.
func CardType(kind string, fields map[string]string) string {
	if kind == "basic" && fields["anki_guid"] != "" {
		front := fields["front"]
		if front == "" {
			front = fields["field_1"]
		}
		if clozeRe.MatchString(front) {
			return "cloze"
		}
	}
	return kind
}

func CardTemplate(kind, template string) string {
	if kind == "cloze" {
		if template == "front" {
			return "cloze_1"
		}
		if index, ok := strings.CutPrefix(template, "card_"); ok {
			return "cloze_" + index
		}
	}
	return template
}

func GenerateCardTemplates(cardTypeName string, fields map[string]string) []string {
	switch cardTypeName {
	case "basic":
		if l, err := ParseLayout(fields["orin_layout"]); err == nil {
			return l.Cards()
		}
		return []string{"front"}
	case "cloze":
		return clozeTemplates(fields["text"])
	default:
		return []string{"front"}
	}
}

func clozeTemplates(text string) []string {
	matches := clozeRe.FindAllStringSubmatch(text, -1)
	seen := map[int]struct{}{}
	for _, m := range matches {
		n, _ := strconv.Atoi(m[1])
		seen[n] = struct{}{}
	}
	if len(seen) == 0 {
		return []string{"cloze_1"}
	}
	nums := make([]int, 0, len(seen))
	for n := range seen {
		nums = append(nums, n)
	}
	sort.Ints(nums)
	out := make([]string, len(nums))
	for i, n := range nums {
		out[i] = fmt.Sprintf("cloze_%d", n)
	}
	return out
}

var completeCloze = regexp.MustCompile(`\{\{c[1-9][0-9]{0,8}::([^{}]+)\}\}`)

func validateFields(kind string, fields map[string]string) error {
	if raw := fields["orin_layout"]; raw != "" {
		if _, err := ParseLayout(raw); err != nil || kind != "basic" || clozeRe.MatchString(fields["front"]) {
			return ErrLayout
		}
	}
	if kind == "cloze" {
		text := fields["text"]
		matches := completeCloze.FindAllStringSubmatch(text, -1)
		if len(matches) == 0 || len(matches) != strings.Count(text, "{{c") {
			return fmt.Errorf("complete each hidden part before saving")
		}
		for _, m := range matches {
			answer, _, _ := strings.Cut(m[1], "::")
			if Plain(answer) == "" {
				return fmt.Errorf("hidden answers cannot be empty")
			}
		}
	} else if Plain(fields["front"]) == "" || Plain(fields["back"]) == "" {
		return fmt.Errorf("both front and back are required")
	}
	return nil
}

// Generated cloze proposals map one approval to one scheduled card.
func SingleCloze(text string) bool {
	return validateFields("cloze", map[string]string{"text": text}) == nil && strings.Count(text, "{{c1::") == 1 && strings.Count(text, "{{c") == 1 && Plain(completeCloze.ReplaceAllString(text, "")) != ""
}
