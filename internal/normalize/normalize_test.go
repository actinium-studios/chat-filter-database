package normalize

import "testing"

func TestNormalize(t *testing.T) {
	zalgo := "b" + "\u0337\u0327" + "a\u0334" + "d\u0336" + "word"
	cases := []struct{ in, want string }{
		{"BadWord", "badword"},
		{"bádwórd", "badword"},
		{"b4dw0rd", "badword"},
		{zalgo, "badword"},
		{"bad\u200Bword", "badword"},
		{"ｂａｄｗｏｒｄ", "badword"},
		{"b\u0430dword", "badword"}, // Cyrillic a
		{"B.a-D w_o r d", "badword"},
		{"Straße", "strasse"},
		{"がっこう", "がっこう"},       // kana marks must survive
		{"ภาษาไทย", "ภาษาไทย"}, // Thai marks must survive
	}
	for _, c := range cases {
		if got := Normalize(c.in, Options{StripSeparators: true}); got != c.want {
			t.Errorf("Normalize(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestKeepSeparators(t *testing.T) {
	if got := Normalize("  Hello,   W0rld! ", Options{}); got != "hello, world!" {
		t.Errorf("got %q", got)
	}
}

func TestCollapse(t *testing.T) {
	if got := Collapse("baaadwooord"); got != "badword" {
		t.Errorf("got %q", got)
	}
}

func TestFoldTable(t *testing.T) {
	ft := FoldTable()
	for k, v := range map[string]string{"é": "e", "É": "e", "ß": "ss", "\u0430": "a", "ｂ": "b"} {
		if ft[k] != v {
			t.Errorf("fold[%q] = %q, want %q", k, ft[k], v)
		}
	}
}
