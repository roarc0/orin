package notes

import (
	"regexp"
	"strings"
)

// Only exact, attribute-restricted formatting tokens are shared with Anki.
var FormatTag = regexp.MustCompile(`(?i)</?(?:b|i)>|<span style="color: ?#[a-f0-9]{6};?">|</span>`)

func Plain(text string) string { return strings.TrimSpace(FormatTag.ReplaceAllString(text, "")) }
