# chat-filter-database

**An open-source database of categorized slurs and hateful language for chat filtering and content moderation, created by Actinium Studios and free for anyone to use.**

> [!WARNING]
> This repository contains sensitive or harmful language used exclusively for moderation and filtering.

> [!IMPORTANT]
> This repo contains English only blocked words if you would like to add different languages please make a PR.

---

## Purpose
Actinium Studios needs a database of harmful language, to filter chat messages without using AI or automated systems to do it for you, which can sometimes filter messages that have no harmful languages.

## How to use
1. Make sure you have go and in the directory of where the source is located
2. Run
```bash
go run ./cmd/generate --out out
```
Rest coming soon.

## Sources
We use multiple sources for getting our lists.
Safetext: https://github.com/r-db/safetext/

## License

**Code:** the source code in this repository is licensed under the
[Mozilla Public License 2.0](LICENSE). If you modify a file from this project
and distribute it, share your changes to that file under the MPL. You can
combine this code with your own code under any license.

**Generated files:** the files this tool produces (`blocked-*.json`, `.lua`,
`.txt`, and `normalization.*`) can be used in any project, commercial or not,
with no attribution required. Using them does not put your game under the MPL.

**Wordlist data:** entries in `wordlists/` keep the license of their original
source, as recorded in the `source` column. See `CONTRIBUTING.md` for what
contributors may add.
