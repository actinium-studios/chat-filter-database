// Package emit writes the generated word list (and normalization rules) in
// different formats. Adding a format = adding a Writer and registering it.
package emit

import (
	"io"
	"sort"
)

// Data is what every writer receives.
type Data struct {
	Base       string // output base name, e.g. "blocked-slurs"
	Version    string
	Categories []string
	Words      []string
}

// Writer produces one output file.
type Writer interface {
	Filename(base string) string
	Write(w io.Writer, d Data) error
}

// Formats maps a --format name to the writers it produces.
var Formats = map[string][]Writer{
	"json":  {JSON{}},
	"lua":   {Lua{}},
	"txt":   {Txt{}},
	"rules": {RulesJSON{}, RulesLua{}},
	"js":    {JS{}, JSTypes{}},
	"gd":    {GDScript{}},
	"cs":    {CSharp{}},
	"cpp":   {CPP{}},
}

// Names returns the registered format names, sorted.
func Names() []string {
	var n []string
	for k := range Formats {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}
