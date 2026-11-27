package emit

import (
	"encoding/json"
	"io"
)

// JSON writes {"version", "categories", "count", "words"}.
type JSON struct{}

func (JSON) Filename(base string) string { return base + ".json" }

func (JSON) Write(w io.Writer, d Data) error {
	cats, words := d.Categories, d.Words
	if cats == nil {
		cats = []string{}
	}
	if words == nil {
		words = []string{}
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(map[string]any{
		"version":    d.Version,
		"categories": cats,
		"count":      len(words),
		"words":      words,
	})
}
