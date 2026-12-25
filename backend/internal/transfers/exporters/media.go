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
	"strings"

	"github.com/klauspost/compress/zstd"
	"github.com/roarc/orin/backend/internal/notes"
	"google.golang.org/protobuf/encoding/protowire"
)

type mediaFiles map[string][]byte

func mediaType(data []byte) string {
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/webp", "audio/mpeg":
		return mime
	case "audio/wave", "audio/x-wav":
		return "audio/wav"
	case "application/ogg":
		return "audio/ogg"
	}
	if len(data) > 2 && data[0] == 0xff && data[1]&0xe0 == 0xe0 {
		return "audio/mpeg"
	}
	return ""
}

func (files mediaFiles) packageField(text string) string {
	replace := func(tag string) string {
		parts := notes.ImageTag.FindStringSubmatch(tag)
		kind := "image/"
		if parts == nil {
			parts = notes.AudioTag.FindStringSubmatch(tag)
			kind = "audio/"
		}
		if parts == nil {
			return tag
		}
		data, err := base64.StdEncoding.DecodeString(parts[2])
		if err != nil || mediaType(data) != kind+parts[1] {
			return "[invalid media]"
		}
		ext := parts[1]
		if ext == "mpeg" {
			ext = "mp3"
		}
		name := fmt.Sprintf("orin-%x.%s", sha256.Sum256(data), ext)
		files[name] = data
		if kind == "audio/" {
			return "[sound:" + name + "]"
		}
		return `<img src="` + name + `">`
	}
	return notes.FormatTag.ReplaceAllStringFunc(ankiHTML(text), replace)
}

var mediaRef = regexp.MustCompile(`(?i)<img\s+[^>]*?src=["']([^"']+)["'][^>]*>|\[sound:([^\]]+)\]`)

func readMember(f *zip.File, limit int64, compressed bool) []byte {
	if f == nil || f.UncompressedSize64 > uint64(limit+65536) {
		return nil
	}
	r, err := f.Open()
	if err != nil {
		return nil
	}
	defer r.Close()
	var input io.Reader = r
	if compressed {
		dec, err := zstd.NewReader(r, zstd.WithDecoderMaxMemory(16<<20), zstd.WithDecoderConcurrency(1))
		if err != nil {
			return nil
		}
		defer dec.Close()
		input = dec
	}
	data, err := io.ReadAll(io.LimitReader(input, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil
	}
	return data
}

// Modern Anki stores repeated MediaEntry messages (field 1), each with name in field 1.
func names(data []byte) [][]byte {
	var values [][]byte
	for len(data) > 0 {
		num, kind, n := protowire.ConsumeTag(data)
		if n < 0 {
			return nil
		}
		data = data[n:]
		if num == 1 && kind == protowire.BytesType {
			value, m := protowire.ConsumeBytes(data)
			if m < 0 {
				return nil
			}
			values = append(values, value)
			data = data[m:]
		} else {
			m := protowire.ConsumeFieldValue(num, kind, data)
			if m < 0 {
				return nil
			}
			data = data[m:]
		}
	}
	return values
}

// Manifest names never touch the filesystem. Bound expanded bytes including repeated references.
func mediaResolver(data []byte) (func(string) string, error) {
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	members := map[string]*zip.File{}
	for _, f := range archive.File {
		members[f.Name] = f
	}
	modern := members["collection.anki21b"] != nil
	manifest := map[string]string{}
	raw := readMember(members["media"], 2<<20, modern)
	if modern {
		for i, entry := range names(raw) {
			if fields := names(entry); len(fields) > 0 {
				manifest[strconv.Itoa(i)] = string(fields[0])
			}
		}
	} else if len(raw) > 0 && json.Unmarshal(raw, &manifest) != nil {
		return nil, fmt.Errorf("invalid Anki media manifest")
	}
	refs := map[string]*zip.File{}
	for number, name := range manifest {
		if n, err := strconv.Atoi(number); err == nil && n >= 0 {
			refs[name] = members[number]
		}
	}
	remaining := int64(64 << 20)
	return func(text string) string {
		return mediaRef.ReplaceAllStringFunc(text, func(tag string) string {
			if notes.ImageTag.MatchString(tag) {
				return tag
			}
			parts := mediaRef.FindStringSubmatch(tag)
			sound := parts[2] != ""
			b := readMember(refs[parts[1]+parts[2]], min(remaining, 2<<20), modern)
			remaining -= int64(len(b))
			mime := mediaType(b)
			if sound != strings.HasPrefix(mime, "audio/") || mime == "" {
				return "[media unavailable]"
			}
			src := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b)
			if sound {
				return `<audio controls src="` + src + `"></audio>`
			}
			return `<img src="` + src + `">`
		})
	}, nil
}
