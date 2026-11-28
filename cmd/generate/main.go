// Command chat-filter-database generates blocklist files (JSON, Lua, text) and the
// normalization rules needed to match them, from categorized wordlists.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/actinium-studios/chat-filter-database/internal/emit"
	"github.com/actinium-studios/chat-filter-database/internal/words"
)

// set at release time: -ldflags "-X main.version=v1.2.3"
var version = "dev"

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", a...)
	os.Exit(1)
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.ToLower(strings.TrimSpace(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func main() {
	in := flag.String("in", "wordlists", "wordlist .csv file, or a directory of .csv files")
	whitelist := flag.String("whitelist", "wordlists/whitelist.txt", "whitelist file (optional if it does not exist)")
	out := flag.String("out", "out", "output directory")
	name := flag.String("name", "blocked", "base name of the output files")
	format := flag.String("format", "all", "comma-separated: "+strings.Join(emit.Names(), ",")+" or all")
	categories := flag.String("categories", "all", "comma-separated categories to include, or all")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}

	// formats
	var chosen []string
	if *format == "all" {
		chosen = emit.Names()
	} else {
		for _, f := range splitList(*format) {
			if _, ok := emit.Formats[f]; !ok {
				fail("unknown format %q (available: %s)", f, strings.Join(emit.Names(), ", "))
			}
			chosen = append(chosen, f)
		}
	}

	// categories
	var catSet map[string]bool
	if c := splitList(*categories); !(len(c) == 1 && c[0] == "all") && len(c) > 0 {
		catSet = map[string]bool{}
		for _, x := range c {
			catSet[x] = true
		}
	}

	entries, err := words.LoadPath(*in)
	if err != nil {
		fail("%v", err)
	}
	wl, err := words.LoadWhitelist(*whitelist)
	if err != nil && !os.IsNotExist(err) {
		fail("%v", err)
	}

	list, usedCats, empty := words.Build(entries, wl, catSet)
	if len(empty) > 0 {
		fmt.Fprintf(os.Stderr, "warning: %d entries normalize to nothing and were skipped (emoji-only or symbol-only entries are not supported): %s\n", len(empty), strings.Join(empty, " "))
	}
	if len(list) == 0 {
		fail("no words matched (categories: %s)", *categories)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail("%v", err)
	}

	data := emit.Data{Base: *name, Version: version, Categories: usedCats, Words: list}
	for _, f := range chosen {
		for _, w := range emit.Formats[f] {
			path := filepath.Join(*out, w.Filename(*name))
			fh, err := os.Create(path)
			if err != nil {
				fail("%v", err)
			}
			if err := w.Write(fh, data); err != nil {
				fh.Close()
				fail("%s: %v", path, err)
			}
			if err := fh.Close(); err != nil {
				fail("%s: %v", path, err)
			}
			fmt.Println("wrote", path)
		}
	}
	fmt.Printf("%d words, categories: %s\n", len(list), strings.Join(usedCats, ", "))
}
