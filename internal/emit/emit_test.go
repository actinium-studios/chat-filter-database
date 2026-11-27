package emit

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLuaEscaping(t *testing.T) {
	d := Data{Version: "test", Categories: []string{"slur"}, Words: []string{`a"b`, `c\d`, "e\nf", "é"}}
	var buf bytes.Buffer
	if err := (Lua{}).Write(&buf, d); err != nil {
		t.Fatal(err)
	}
	out := buf.String()
	for _, want := range []string{`["a\"b"] = true`, `["c\\d"] = true`, `["e\010f"] = true`, `["é"] = true`} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in:\n%s", want, out)
		}
	}
}

func TestJSONValid(t *testing.T) {
	var buf bytes.Buffer
	if err := (JSON{}).Write(&buf, Data{Version: "v", Words: []string{"a<b", "é"}}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Count int      `json:"count"`
		Words []string `json:"words"`
	}
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Count != 2 || got.Words[0] != "a<b" {
		t.Errorf("unexpected: %+v", got)
	}
}

func TestRulesJSONValid(t *testing.T) {
	var buf bytes.Buffer
	if err := (RulesJSON{}).Write(&buf, Data{}); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(buf.Bytes()) {
		t.Error("invalid JSON")
	}
}

func TestPortNamesAndQuoting(t *testing.T) {
	if got := pascal("blocked-slurs"); got != "BlockedSlurs" {
		t.Errorf("pascal = %q", got)
	}
	if got := snake("Blocked-Slurs"); got != "blocked_slurs" {
		t.Errorf("snake = %q", got)
	}
	if got := pascal("2fast"); got != "Blocked2fast" {
		t.Errorf("pascal digit = %q", got)
	}
	if got := cppQuote("a\"b\\c?é"); got != `"a\"b\\c\?\303\251"` {
		t.Errorf("cppQuote = %s", got)
	}
	if got := csQuote("a\nb"); got != `"a\u000Ab"` {
		t.Errorf("csQuote = %s", got)
	}
}

func TestPortsRender(t *testing.T) {
	d := Data{Base: "blocked-slurs", Version: "v1", Categories: []string{"slur"}, Words: []string{"badword"}}
	want := map[string][]string{
		"js":  {"export function isBlocked", `"badword"`},
		"gd":  {"class_name BlockedSlurs", `"badword": true`},
		"cs":  {"public static class BlockedSlurs", `"badword"`},
		"cpp": {"namespace blocked_slurs", `"badword"`},
	}
	for format, needles := range want {
		var buf bytes.Buffer
		if err := Formats[format][0].Write(&buf, d); err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		for _, n := range needles {
			if !strings.Contains(buf.String(), n) {
				t.Errorf("%s output missing %q", format, n)
			}
		}
	}
}
