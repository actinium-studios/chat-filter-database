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
	got, cats := Build(entries, []string{"Class"}, map[string]bool{"slur": true})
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
