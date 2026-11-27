package normalize

// Leet maps common character substitutions back to letters.
// "!" and "+" are deliberately left out: they appear at the end of normal
// sentences and would break whole-word matching ("bad!" -> "badi").
var Leet = map[rune]rune{
	'0': 'o', '1': 'i', '3': 'e', '4': 'a', '5': 's', '7': 't',
	'@': 'a', '$': 's',
}

// Confusables maps lowercase lookalike letters from other scripts to ASCII.
// This is a small hand-picked set, not the full Unicode confusables.txt.
// Extend it by PR; every addition is picked up by the Lua/JSON rule files.
var Confusables = map[rune]rune{
	// Cyrillic
	'а': 'a', 'в': 'b', 'с': 'c', 'е': 'e', 'н': 'h', 'і': 'i', 'ј': 'j',
	'к': 'k', 'м': 'm', 'о': 'o', 'р': 'p', 'ѕ': 's', 'т': 't', 'у': 'y',
	'х': 'x', 'ԁ': 'd', 'һ': 'h', 'ԛ': 'q', 'ԝ': 'w',
	// Greek
	'α': 'a', 'β': 'b', 'ε': 'e', 'η': 'n', 'ι': 'i', 'κ': 'k', 'ν': 'v',
	'ο': 'o', 'ρ': 'p', 'τ': 't', 'υ': 'u', 'χ': 'x',
	// Other
	'ı': 'i', // Turkish dotless i
}

// Extras are letters that Unicode decomposition does not split apart.
var Extras = map[rune]string{
	'ß': "ss", 'æ': "ae", 'œ': "oe", 'ø': "o", 'đ': "d", 'ð': "d",
	'ł': "l", 'þ': "th", 'ħ': "h", 'ŧ': "t",
}

// InvisibleRanges are code point ranges removed from input (zero-width
// characters, bidi controls, soft hyphen, tag characters, filler characters).
var InvisibleRanges = [][2]rune{
	{0x00AD, 0x00AD}, {0x180E, 0x180E}, {0x200B, 0x200F},
	{0xFE00, 0xFE0F}, // variation selectors (emoji "VS16" etc.)
	{0x202A, 0x202E}, {0x2060, 0x2064}, {0x3164, 0x3164},
	{0xFEFF, 0xFEFF}, {0xE0000, 0xE007F},
}

// SeparatorRanges are symbol and punctuation blocks (emoji, arrows, dingbats,
// CJK punctuation...). Ports treat these characters as spaces, so an emoji
// next to a word does not glue onto it ("badword😀" is still "badword").
// Characters in the fold table (circled letters, fullwidth forms, super/
// subscripts...) are folded first and are not affected.
var SeparatorRanges = [][2]rune{
	{0x00A0, 0x00BF}, {0x00D7, 0x00D7}, {0x00F7, 0x00F7},
	{0x2000, 0x2BFF}, {0x2E00, 0x2E7F}, {0x3000, 0x303F},
	{0x1F000, 0x1FAFF},
}

func init() {
	// Emoji that stand in for letters: regional indicators and the negative
	// circled / negative squared letters. Unicode has no decomposition for
	// these, so they are added by hand.
	for i := rune(0); i < 26; i++ {
		l := 'a' + i
		Confusables[0x1F1E6+i] = l // regional indicators
		Confusables[0x1F150+i] = l // negative circled
		Confusables[0x1F170+i] = l // negative squared (the "B button" etc.)
	}
}

// MarkRanges lists the main combining-mark blocks. The Go implementation
// strips every Unicode Mn/Me character; this list is for ports that cannot.
var MarkRanges = [][2]rune{
	{0x0300, 0x036F}, {0x1AB0, 0x1AFF}, {0x1DC0, 0x1DFF},
	{0x20D0, 0x20FF}, {0xFE20, 0xFE2F},
}

// CollapseMinLen: repeat-collapsing ("baaad" -> "bad") only applies to words
// whose collapsed form is at least this long. Without a minimum, "ass" would
// collapse to "as" and block ordinary text.
const CollapseMinLen = 4

// Pipeline documents the normalization order for implementers of ports.
var Pipeline = []string{
	"1. Unicode NFKD decomposition (Go only; Lua ports use the fold table instead)",
	"2. Drop invisible characters (invisible_ranges)",
	"2b. Treat characters in separator_ranges (emoji, symbols, punctuation) as spaces, unless the fold table maps them to a letter or digit",
	"3. Drop combining marks (mark_ranges), except after scripts that use marks for meaning (Thai, Indic, Arabic, Hebrew, kana, etc.)",
	"4. Lowercase and fold lookalikes/accents to ASCII (fold table)",
	"5. Apply leet substitutions (leet table)",
	"6. Tokenize on anything that is not a letter or digit",
	"7. Look each token up in the word set; also look up the token with repeated letters collapsed when the collapsed word is at least collapse_min_word_length long",
	"8. Join runs of consecutive single-character tokens (\"b a d\", \"b.a.d\") and look those up too",
}
