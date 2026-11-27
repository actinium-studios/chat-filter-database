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
