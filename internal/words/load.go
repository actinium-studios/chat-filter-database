// Package words loads categorized wordlists and turns them into the final
// normalized, deduplicated list.
package words

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/actinium-studios/chat-filter-database/internal/normalize"
)

// Entry is one raw line of a wordlist: word,category,source.
type Entry struct {
	Word     string
	Category string
	Source   string
}

var categoryRe = regexp.MustCompile(`^[a-z0-9_-]+$`)

// Parse reads CSV lines of the form "word,category,source". Category and
// source are optional (category defaults to "general"). Lines starting with
// # are comments.
func Parse(r io.Reader, name string) ([]Entry, error) {
	cr := csv.NewReader(r)
	cr.Comment = '#'
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true

	var out []Entry
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		word := strings.TrimSpace(rec[0])
		if word == "" {
			continue
		}
		e := Entry{Word: word, Category: "general"}
		if len(rec) > 1 && strings.TrimSpace(rec[1]) != "" {
			e.Category = strings.ToLower(strings.TrimSpace(rec[1]))
		}
		if len(rec) > 2 {
			e.Source = strings.TrimSpace(rec[2])
		}
		if !categoryRe.MatchString(e.Category) {
			return nil, fmt.Errorf("%s: invalid category %q (use a-z, 0-9, _ or -)", name, e.Category)
		}
		out = append(out, e)
	}
	return out, nil
}

// LoadPath loads one .csv file, or every .csv file in a directory.
func LoadPath(path string) ([]Entry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	files := []string{path}
	if info.IsDir() {
		files, err = filepath.Glob(filepath.Join(path, "*.csv"))
		if err != nil {
			return nil, err
		}
		sort.Strings(files)
		if len(files) == 0 {
			return nil, fmt.Errorf("no .csv files in %s", path)
		}
	}
	var all []Entry
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			return nil, err
		}
		entries, err := Parse(fh, f)
		fh.Close()
		if err != nil {
			return nil, err
		}
		all = append(all, entries...)
	}
	return all, nil
}

// LoadWhitelist reads a plain text file with one word per line (# comments).
func LoadWhitelist(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	return out, sc.Err()
}

// ListOptions are the normalization options used for stored words.
var ListOptions = normalize.Options{StripSeparators: true}

// Build normalizes, filters by category (nil/empty = all), removes
// whitelisted words, dedupes and sorts. It also returns the categories that
// actually contributed words, and the raw entries that normalized to nothing
// (for example emoji-only entries) and were therefore dropped.
func Build(entries []Entry, whitelist []string, cats map[string]bool) (words, usedCats, empty []string) {
	skip := map[string]bool{}
	for _, w := range whitelist {
		skip[normalize.Normalize(w, ListOptions)] = true
	}
	seen := map[string]bool{}
	catSeen := map[string]bool{}
	for _, e := range entries {
		if len(cats) > 0 && !cats[e.Category] {
			continue
		}
		n := normalize.Normalize(e.Word, ListOptions)
		if n == "" {
			empty = append(empty, e.Word)
			continue
		}
		if skip[n] || seen[n] {
			continue
		}
		seen[n] = true
		catSeen[e.Category] = true
		words = append(words, n)
	}
	for c := range catSeen {
		usedCats = append(usedCats, c)
	}
	sort.Strings(words)
	sort.Strings(usedCats)
	return words, usedCats, empty
}
