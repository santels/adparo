package pdf

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"testing"
)

func TestRenderRejectsUnsupportedMarkdown(t *testing.T) {
	for _, tt := range []struct {
		name    string
		source  string
		message string
	}{
		{name: "table", source: "| A | B |\n|---|---|\n| 1 | 2 |", message: "Table"},
		{name: "HTML", source: "Description <strong>here</strong>", message: "RawHTML"},
		{name: "relative link", source: "[Portfolio](./portfolio.html)", message: "unsupported PDF link target"},
		{name: "fragment link", source: "[Projects](#projects)", message: "unsupported PDF link target"},
		{name: "supplementary character", source: "Name \U0001F600", message: "unsupported PDF character U+1F600"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			data, err := Render([]byte(tt.source))
			if data != nil || err == nil || !strings.Contains(err.Error(), tt.message) {
				t.Fatalf("Render returned %d bytes and error %v, want only error containing %q",
					len(data), err, tt.message)
			}
		})
	}
}

func TestRenderWrapsBulletAcrossPages(t *testing.T) {
	words := make([]string, 500)
	for i := range words {
		words[i] = fmt.Sprintf("marker-%04d", i)
	}
	data, err := Render([]byte("- " + strings.Join(words, " ")))
	if err != nil {
		t.Fatal(err)
	}
	pageStreams := regexp.MustCompile(`(?m)^<</Filter /FlateDecode /Length \d+>>\nstream\n`)
	pages := pageStreams.FindAllIndex(data, -1)
	if len(pages) < 2 {
		t.Fatalf("bullet occupied %d page(s), want at least two", len(pages))
	}
	var content bytes.Buffer
	for _, page := range pages {
		reader, err := zlib.NewReader(bytes.NewReader(data[page[1]:]))
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(&content, reader)
		if err := errors.Join(err, reader.Close()); err != nil {
			t.Fatal(err)
		}
	}
	if count := bytes.Count(content.Bytes(), pdfText("•")); count != 1 {
		t.Errorf("bullet marker occurs %d times, want once", count)
	}
	previous := -1
	for _, word := range words {
		token := pdfText(word)
		at := bytes.Index(content.Bytes(), token)
		if at <= previous || bytes.Count(content.Bytes(), token) != 1 {
			t.Fatalf("%s missing, repeated, or out of order", word)
		}
		previous = at
	}
}

func pdfText(text string) []byte {
	var encoded []byte
	for _, char := range text {
		encoded = binary.BigEndian.AppendUint16(encoded, uint16(char))
	}
	return encoded
}
