package pdf

import (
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
