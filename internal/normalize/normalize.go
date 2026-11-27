// Package normalize reduces text to a plain comparable form so that accents,
// Zalgo, zero-width characters, lookalike letters and leetspeak all collapse
// to the same string as the original word.
package normalize

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Options controls the optional steps of Normalize.
type Options struct {
	// StripSeparators removes everything that is not a letter, digit or
	// mark, so "b.a.d w o r d" becomes "badword". Without it, whitespace is
	// collapsed to single spaces and punctuation is kept.
	StripSeparators bool
	// CollapseRepeats squeezes runs of the same character ("baaad" -> "bad").
	CollapseRepeats bool
}

// scripts whose combining marks carry meaning and must not be stripped.
var markScripts = []*unicode.RangeTable{
	unicode.Arabic, unicode.Hebrew, unicode.Devanagari, unicode.Bengali,
	unicode.Gurmukhi, unicode.Gujarati, unicode.Oriya, unicode.Tamil,
	unicode.Telugu, unicode.Kannada, unicode.Malayalam, unicode.Sinhala,
	unicode.Thai, unicode.Lao, unicode.Tibetan, unicode.Myanmar,
	unicode.Khmer, unicode.Hiragana, unicode.Katakana,
}

// IsInvisible reports whether r is removed from input.
func IsInvisible(r rune) bool {
	for _, rg := range InvisibleRanges {
		if r >= rg[0] && r <= rg[1] {
			return true
		}
	}
	return false
}

func isMark(r rune) bool { return unicode.In(r, unicode.Mn, unicode.Me) }

func keepsMarks(base rune) bool { return base != 0 && unicode.In(base, markScripts...) }

// Fold lowercases r and maps accents-free lookalikes and special letters to
// ASCII. It does not apply leet substitutions.
func Fold(r rune) string {
	r = unicode.ToLower(r)
	if s, ok := Extras[r]; ok {
		return s
	}
	if c, ok := Confusables[r]; ok {
		return string(c)
	}
	return string(r)
}

func normalize(s string, o Options, leet bool) string {
	s = norm.NFKD.String(s)
	var b strings.Builder
	var base rune
	for _, r := range s {
		if IsInvisible(r) {
			continue
		}
		if isMark(r) {
			if keepsMarks(base) {
				b.WriteRune(r)
			}
			continue
		}
		base = r
		for _, fr := range Fold(r) {
			if m, ok := Leet[fr]; ok && leet {
				fr = m
			}
			b.WriteRune(fr)
		}
	}
	out := norm.NFC.String(b.String())

	if o.StripSeparators {
		out = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) {
				return r
			}
			return -1
		}, out)
	} else {
		out = strings.Join(strings.Fields(out), " ")
	}
	if o.CollapseRepeats {
		out = Collapse(out)
	}
	return out
}

// Normalize returns the comparable form of s.
func Normalize(s string, o Options) string { return normalize(s, o, true) }

// Collapse squeezes runs of the same rune into one.
func Collapse(s string) string {
	var b strings.Builder
	var prev rune = -1
	for _, r := range s {
		if r == prev {
			continue
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

func isASCIIAlnum(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// FoldTable builds the character->ASCII table for ports (like Lua) that have
// no Unicode normalization. Keys are single characters, both upper and lower
// case, so ports do not need Unicode-aware lowercasing.
func FoldTable() map[string]string {
	ranges := [][2]rune{
		{0x00A0, 0x024F}, // Latin-1 supplement, Latin Extended-A/B
		{0x0370, 0x03FF}, // Greek
		{0x0400, 0x04FF}, // Cyrillic
		{0x1E00, 0x1EFF}, // Latin Extended Additional
		{0xFF01, 0xFF5E}, // Fullwidth forms
	}
	t := map[string]string{}
	for _, rg := range ranges {
		for r := rg[0]; r <= rg[1]; r++ {
			out := normalize(string(r), Options{}, false)
			if out != string(r) && isASCIIAlnum(out) {
				t[string(r)] = out
			}
		}
	}
	return t
}
