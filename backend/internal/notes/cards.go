package notes

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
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
