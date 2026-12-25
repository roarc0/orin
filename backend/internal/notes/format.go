package notes

import (
	"regexp"
	"strings"
)

// Only exact, attribute-restricted formatting tokens are shared with Anki.
const imagePattern = `<img src="data:image/(jpeg|png|webp);base64,([a-z0-9+/]+=*)">`

const audioPattern = `<audio controls src="data:audio/(mpeg|wav|ogg);base64,([a-z0-9+/]+=*)"></audio>`

var AudioTag = regexp.MustCompile(`(?i)` + audioPattern)
var ImageTag = regexp.MustCompile(`(?i)` + imagePattern)

func HasMedia(text string) bool { return ImageTag.MatchString(text) || AudioTag.MatchString(text) }

var FormatTag = regexp.MustCompile(`(?i)</?(?:b|i|ul|ol|li|table|thead|tbody|tr|th|td)>|<span style="color: ?#[a-f0-9]{6};?">|</span>|` + imagePattern + "|" + audioPattern)

func Plain(text string) string {
	text = AudioTag.ReplaceAllString(text, " [audio] ")
	return strings.TrimSpace(FormatTag.ReplaceAllString(ImageTag.ReplaceAllString(text, " [image] "), ""))
}

func PromptKey(text string) string {
	// Different picture or sound prompts must not collapse to the same placeholder.
	if HasMedia(text) {
		return text
	}
	return strings.Join(strings.Fields(strings.ToLower(Plain(text))), " ")
}
