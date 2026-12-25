package notes

import (
	"regexp"
	"strings"
)

// Only exact, attribute-restricted formatting tokens are shared with Anki.
const imagePattern = `<img src="data:image/(jpeg|png|webp);base64,([a-z0-9+/]+=*)">`

var ImageTag = regexp.MustCompile(`(?i)` + imagePattern)
var FormatTag = regexp.MustCompile(`(?i)</?(?:b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<span style="color: ?#[a-f0-9]{6};?">|</span>|` + imagePattern)

func Plain(text string) string {
	return strings.TrimSpace(FormatTag.ReplaceAllString(ImageTag.ReplaceAllString(text, " [image] "), ""))
}
