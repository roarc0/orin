package notes

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var clozeRe = regexp.MustCompile(`\{\{c(\d+)::`)

func GenerateCardTemplates(cardTypeName string, fields map[string]string) []string {
	switch cardTypeName {
	case "basic":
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
	if kind == "cloze" {
		text := fields["text"]
		matches := completeCloze.FindAllStringSubmatch(text, -1)
		if len(matches) == 0 || len(matches) != strings.Count(text, "{{c") {
			return fmt.Errorf("complete each hidden part before saving")
		}
		for _, m := range matches {
			answer, _, _ := strings.Cut(m[1], "::")
			if strings.TrimSpace(answer) == "" {
				return fmt.Errorf("hidden answers cannot be empty")
			}
		}
	} else if strings.TrimSpace(fields["front"]) == "" || strings.TrimSpace(fields["back"]) == "" {
		return fmt.Errorf("both front and back are required")
	}
	return nil
}
