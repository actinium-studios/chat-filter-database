package words

import (
	"strings"
	"testing"
)

func TestParseAndBuild(t *testing.T) {
	src := "# comment\nBadWord,slur,test\nb4dword,slur\nmild,profanity\n\nclass,slur\n"
	entries, err := Parse(strings.NewReader(src), "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries", len(entries))
	}
	got, cats, _ := Build(entries, []string{"Class"}, map[string]bool{"slur": true})
	if len(got) != 1 || got[0] != "badword" {
		t.Errorf("words = %v", got)
	}
	if len(cats) != 1 || cats[0] != "slur" {
		t.Errorf("cats = %v", cats)
	}
}

func TestBadCategory(t *testing.T) {
	if _, err := Parse(strings.NewReader("word,Bad Cat\n"), "t"); err == nil {
		t.Error("expected error")
	}
}

func TestEmptyEntries(t *testing.T) {
	entries, _ := Parse(strings.NewReader("\U0001F600,slur\nreal,slur\n"), "t")
	got, _, empty := Build(entries, nil, nil)
	if len(got) != 1 || len(empty) != 1 {
		t.Errorf("words=%v empty=%v", got, empty)
	}
}
