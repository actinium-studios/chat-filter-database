package filter

import (
	"encoding/json"
	"os"
	"testing"
)

func TestWhole(t *testing.T) {
	f := New([]string{"badword", "ass"}, []string{"classic"})
	hit := []string{
		"you are a badword", "BADWORD", "b4dw0rd", "b.a.d.w.o.r.d", "b a d w o r d",
		"baaadwooord", "bádwórd", "b\u0430dword", "ass", "what an @$$" /* leet */, "bad\u200Bword",
	}
	miss := []string{"hello there", "classic", "I have 5 cats", "assassin", "as is", "bad word", "assss"}
	for _, s := range hit {
		if _, ok := f.Match(s, Whole); !ok {
			t.Errorf("expected hit: %q", s)
		}
	}
	for _, s := range miss {
		if m, ok := f.Match(s, Whole); ok {
			t.Errorf("unexpected hit %q on %q", m, s)
		}
	}
}

func TestSubstringWhitelist(t *testing.T) {
	words := []string{"ass"}
	if _, ok := New(words, nil).Match("classic", Substring); !ok {
		t.Error("substring without whitelist should hit")
	}
	if _, ok := New(words, []string{"classic"}).Match("classic", Substring); ok {
		t.Error("whitelist should mask classic")
	}
	if _, ok := New([]string{"badword"}, nil).Match("xx b a d w o r d xx", Substring); !ok {
		t.Error("spaced word should hit in substring mode")
	}
}

func TestSharedCases(t *testing.T) {
	raw, err := os.ReadFile("../../testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct{ Hit, Miss []string }
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	f := New([]string{"badword", "ass"}, nil)
	for _, s := range c.Hit {
		if _, ok := f.Match(s, Whole); !ok {
			t.Errorf("expected hit: %q", s)
		}
	}
	for _, s := range c.Miss {
		if m, ok := f.Match(s, Whole); ok {
			t.Errorf("unexpected hit %q on %q", m, s)
		}
	}
}
