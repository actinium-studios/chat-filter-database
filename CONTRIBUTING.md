# Contributing

## Adding words

Edit `wordlists/blacklist.csv` (CSV, one entry per line):

```
word,category,source
```

- **category**: `slur`, `hate`, `sexual`, `profanity` (though we are not using), or `general`. Games pick
  which categories they want, so put each word in the most specific one.
  Plain profanity must **not** go in `slur`.
- **source**: where the entry came from (a list, dataset, or "original"), so
  licenses can be tracked. Don't paste data from sources whose license
  forbids redistribution.
- One word per line. Don't add multi-word phrases yet.
- Don't add accent, leetspeak, spacing or Zalgo variants. The normalizer
  handles those. Add the plain word only.

## Whitelist

If a legitimate word gets blocked, add it to `wordlists/whitelist.txt`.

## Code

Run before opening a PR:

```bash
gofmt -l .
go vet ./...
go test ./...
```

New output format: add a file in `internal/emit/` implementing `Writer`, register
it in `Formats`, and add a test with tricky characters (quotes, backslashes,
newlines, non-ASCII).
