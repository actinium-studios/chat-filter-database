package emit

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/template"
	"unicode/utf8"

	"github.com/actinium-studios/chat-filter-database/internal/normalize"
)

// The ports (JS, GDScript, C#, C++) are self-contained files: word list,
// normalization tables and a whole-word filter in one file. The filter logic
// lives in templates/ and mirrors examples/filter.lua and internal/filter.

//go:embed templates/*.tmpl
var tmplFS embed.FS

type kv struct{ K, V string }

type portData struct {
	Base, Version, Class, Ns string
	Categories               []string
	Count                    int
	Words, Collapsed         []string
	Leet, Fold               []kv
	Invisible, Marks         [][2]int
	Separators               [][2]int
	MinLen                   int
}

func sortedKV(m map[string]string) []kv {
	out := make([]kv, 0, len(m))
	for k, v := range m {
		out = append(out, kv{k, v})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].K < out[j].K })
	return out
}

func buildPortData(d Data) portData {
	base := d.Base
	if base == "" {
		base = "blocked"
	}
	p := portData{
		Base: base, Version: d.Version, Categories: d.Categories,
		Count: len(d.Words), Words: d.Words, MinLen: normalize.CollapseMinLen,
		Leet: sortedKV(leetStrings()), Fold: sortedKV(normalize.FoldTable()),
		Invisible: ranges(normalize.InvisibleRanges), Marks: ranges(normalize.MarkRanges),
		Separators: ranges(normalize.SeparatorRanges),
		Class:      pascal(base), Ns: snake(base),
	}
	seen := map[string]bool{}
	for _, w := range d.Words {
		c := normalize.Collapse(w)
		if utf8.RuneCountInString(c) >= normalize.CollapseMinLen && !seen[c] {
			seen[c] = true
			p.Collapsed = append(p.Collapsed, c)
		}
	}
	sort.Strings(p.Collapsed)
	return p
}

func isAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

func parts(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return !isAlnum(r) })
}

// pascal turns "blocked-slurs" into "BlockedSlurs" (valid class name).
func pascal(s string) string {
	var b strings.Builder
	for _, p := range parts(s) {
		b.WriteString(strings.ToUpper(p[:1]) + p[1:])
	}
	out := b.String()
	if out == "" || out[0] >= '0' && out[0] <= '9' {
		out = "Blocked" + out
	}
	return out
}

// snake turns "blocked-slurs" into "blocked_slurs" (valid C++ namespace).
func snake(s string) string {
	out := strings.ToLower(strings.Join(parts(s), "_"))
	if out == "" || out[0] >= '0' && out[0] <= '9' {
		out = "blocked_" + out
	}
	return out
}

// ---- string quoting per language ----

func jsQuote(s string) string {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return strings.TrimSpace(buf.String())
}

// quoteWith writes a double-quoted string, escaping backslash, quote and
// control characters with esc; everything else is written as-is.
func quoteWith(s string, esc func(r rune) string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case r == '"':
			b.WriteString(`\"`)
		case r < 32 || r == 127:
			b.WriteString(esc(r))
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func uEscape(r rune) string { return fmt.Sprintf(`\u%04X`, r) }

func csQuote(s string) string { return quoteWith(s, uEscape) }
func gdQuote(s string) string { return quoteWith(s, uEscape) }

func csChar(s string) string {
	switch s {
	case `\`:
		return `'\\'`
	case `'`:
		return `'\''`
	}
	return "'" + s + "'"
}

// cppQuote escapes every non-ASCII byte as a 3-digit octal escape, so the
// header compiles the same under any source-encoding setting (MSVC included).
func cppQuote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == '\\':
			b.WriteString(`\\`)
		case c == '"':
			b.WriteString(`\"`)
		case c == '?':
			b.WriteString(`\?`)
		case c < 32 || c >= 127:
			fmt.Fprintf(&b, `\%03o`, c)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

func render(w io.Writer, tmplName string, quote func(string) string, extra template.FuncMap, d Data) error {
	funcs := template.FuncMap{"q": quote, "join": strings.Join}
	for k, v := range extra {
		funcs[k] = v
	}
	t, err := template.New(tmplName).Delims("<%", "%>").Funcs(funcs).ParseFS(tmplFS, "templates/"+tmplName)
	if err != nil {
		return err
	}
	return t.ExecuteTemplate(w, tmplName, buildPortData(d))
}

// ---- writers ----

// JS writes an ES module (<name>.mjs).
type JS struct{}

func (JS) Filename(base string) string { return base + ".mjs" }
func (JS) Write(w io.Writer, d Data) error {
	return render(w, "js.tmpl", jsQuote, nil, d)
}

// JSTypes writes TypeScript declarations (<name>.d.mts) for the module.
type JSTypes struct{}

func (JSTypes) Filename(base string) string { return base + ".d.mts" }
func (JSTypes) Write(w io.Writer, d Data) error {
	return render(w, "dts.tmpl", jsQuote, nil, d)
}

// GDScript writes a Godot 4 script (<name>.gd).
type GDScript struct{}

func (GDScript) Filename(base string) string { return base + ".gd" }
func (GDScript) Write(w io.Writer, d Data) error {
	return render(w, "gd.tmpl", gdQuote, nil, d)
}

// CSharp writes a C# static class (<name>.cs).
type CSharp struct{}

func (CSharp) Filename(base string) string { return base + ".cs" }
func (CSharp) Write(w io.Writer, d Data) error {
	return render(w, "cs.tmpl", csQuote, template.FuncMap{"qc": csChar}, d)
}

// CPP writes a C++17 single header (<name>.hpp).
type CPP struct{}

func (CPP) Filename(base string) string { return base + ".hpp" }
func (CPP) Write(w io.Writer, d Data) error {
	return render(w, "hpp.tmpl", cppQuote, nil, d)
}
