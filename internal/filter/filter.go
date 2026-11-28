// Package filter is a reference implementation of the runtime matcher, so
// the generator's rules are testable and other ports have something to copy.
package filter

import (
	"sort"
	"strings"
	"unicode"

	"github.com/actinium-studios/chat-filter-database/internal/normalize"
)

// Mode selects how text is matched against the word list.
type Mode int

const (
	// Whole matches complete words only. This avoids the Scunthorpe
	// problem (blocking "classic" because it contains "ass") and is the
	// recommended default.
	Whole Mode = iota
	// Substring matches words anywhere inside the text with separators
	// removed. It catches more evasions and produces more false positives;
	// the whitelist is applied by masking whitelisted words first.
	Substring
)

// Filter checks text against a word list.
type Filter struct {
	words     map[string]bool
	collapsed map[string]bool
	list      []string
	clist     []string
	whitelist []string
	wlSet     map[string]bool
}

// New builds a Filter. words must already be normalized (as the generator
// output is); whitelist entries are normalized here.
func New(words, whitelist []string) *Filter {
	f := &Filter{
		words:     map[string]bool{},
		collapsed: map[string]bool{},
		wlSet:     map[string]bool{},
	}
	for _, w := range words {
		f.words[w] = true
		f.list = append(f.list, w)
		if c := normalize.Collapse(w); len([]rune(c)) >= normalize.CollapseMinLen && !f.collapsed[c] {
			f.collapsed[c] = true
			f.clist = append(f.clist, c)
		}
	}
	for _, w := range whitelist {
		n := normalize.Normalize(w, normalize.Options{StripSeparators: true})
		if n != "" && !f.wlSet[n] {
			f.wlSet[n] = true
			f.whitelist = append(f.whitelist, n)
		}
	}
	// longest first so "assassin" is masked before "ass"
	sort.Slice(f.whitelist, func(i, j int) bool { return len(f.whitelist[i]) > len(f.whitelist[j]) })
	return f
}

// Match reports the first blocked word found in text, if any.
func (f *Filter) Match(text string, mode Mode) (string, bool) {
	if mode == Substring {
		return f.matchSubstring(text)
	}
	return f.matchWhole(text)
}

func (f *Filter) checkToken(tok string) (string, bool) {
	if f.wlSet[tok] {
		return "", false
	}
	if f.words[tok] {
		return tok, true
	}
	c := normalize.Collapse(tok)
	if len([]rune(c)) >= normalize.CollapseMinLen && f.collapsed[c] {
		return c, true
	}
	return "", false
}

func (f *Filter) matchWhole(text string) (string, bool) {
	n := normalize.Normalize(text, normalize.Options{})
	tokens := strings.FieldsFunc(n, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r)
	})
	// Re-split keeping single characters that were separated by punctuation
	// ("b.a.d") by also joining runs of one-character tokens.
	var run []string
	flush := func() (string, bool) {
		if len(run) >= 2 {
			return f.checkToken(strings.Join(run, ""))
		}
		return "", false
	}
	for _, t := range tokens {
		if m, ok := f.checkToken(t); ok {
			return m, true
		}
		if len([]rune(t)) == 1 {
			run = append(run, t)
			continue
		}
		if m, ok := flush(); ok {
			return m, true
		}
		run = run[:0]
	}
	return flush()
}

func (f *Filter) matchSubstring(text string) (string, bool) {
	s := normalize.Normalize(text, normalize.Options{StripSeparators: true})
	for _, w := range f.whitelist {
		s = strings.ReplaceAll(s, w, " ")
	}
	for _, w := range f.list {
		if strings.Contains(s, w) {
			return w, true
		}
	}
	c := normalize.Collapse(s)
	for _, w := range f.clist {
		if strings.Contains(c, w) {
			return w, true
		}
	}
	return "", false
}
