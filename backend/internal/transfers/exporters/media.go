package exporters

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"

	"github.com/roarc/orin/backend/internal/notes"
)

type mediaFiles map[string][]byte

func (files mediaFiles) packageField(text string) string {
	return notes.ImageTag.ReplaceAllStringFunc(ankiHTML(text), func(tag string) string {
		parts := notes.ImageTag.FindStringSubmatch(tag)
		data, err := base64.StdEncoding.DecodeString(parts[2])
		if err != nil || http.DetectContentType(data) != "image/"+parts[1] {
			return "[invalid image]"
		}
		name := fmt.Sprintf("orin-%x.%s", sha256.Sum256(data), parts[1])
		files[name] = data
		return `<img src="` + name + `">`
	})
}

var mediaRef = regexp.MustCompile(`(?i)<img\s+src=["']([^"']+)["']\s*/?>`)

func readMember(f *zip.File, limit int64) []byte {
	if f == nil || f.UncompressedSize64 > uint64(limit) {
		return nil
	}
	r, err := f.Open()
	if err != nil {
		return nil
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil
	}
	return data
}

// Read only numbered entries in the JSON manifest. No filenames touch the filesystem.
func mediaResolver(data []byte) (func(string) string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	members := map[string]*zip.File{}
	for _, f := range archive.File {
		members[f.Name] = f
	}
	var manifest map[string]string
	refs := map[string]*zip.File{}
	if json.Unmarshal(readMember(members["media"], 2<<20), &manifest) == nil {
		for number, name := range manifest {
			if n, err := strconv.Atoi(number); err == nil && n >= 0 {
				refs[name] = members[number]
			}
		}
	}
	remaining := 64 << 20
	return func(text string) string {
		return mediaRef.ReplaceAllStringFunc(text, func(tag string) string {
			if notes.ImageTag.MatchString(tag) {
				return tag
			}
			f := refs[mediaRef.FindStringSubmatch(tag)[1]]
			if f == nil || f.UncompressedSize64 > uint64(remaining) {
				return "[image unavailable]"
			}
			remaining -= int(f.UncompressedSize64)
			b := readMember(f, 1<<20)
			mime := http.DetectContentType(b)
			if mime != "image/png" && mime != "image/jpeg" && mime != "image/webp" {
				return "[image unavailable]"
			}
			return `<img src="data:` + mime + ";base64," + base64.StdEncoding.EncodeToString(b) + `">`
		})
	}, nil
}
