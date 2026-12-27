# Linux Explorer — Go / SQLite preview

This is the first stage of the Linux Explorer redesign. It adds the Go command
dictionary **alongside**, not in place of, the original Bash program. The
existing Debian package and legacy `./linux-explorer` script are unchanged.

## Build from source (Ubuntu)

Install Go 1.23 or later using your preferred Go installation method. Confirm
that `go version` reports at least 1.23. The pure-Go SQLite driver includes FTS5;
no separate SQLite executable, C compiler, API key, AI model, or database
server is needed.

From the repository root:

```bash
go version
go mod download
mkdir -p build
go build -o build/linux-explorer ./cmd/linux-explorer
go test ./...
go vet ./...
```

The first `go mod download` fetches the pinned dependencies recorded in
`go.mod` and `go.sum`. Run `go mod tidy` when changing dependencies and review
any changes to both files. Subsequent builds can use the downloaded module cache. The
dictionary itself requires no internet connection. The optional external
manual/TLDR viewers have their own installation and network requirements.

**Do not use `go build -o linux-explorer`**: that filename already belongs to
the original tracked Bash program. Build into the ignored `build/` directory.

## Use

```bash
./build/linux-explorer
./build/linux-explorer search "find large files"
./build/linux-explorer search "what is eating up all my hard drive space?"
./build/linux-explorer search "delete a folder"
./build/linux-explorer show df
./build/linux-explorer list
./build/linux-explorer --help
```

Type your question in the terminal search box. The results update as you type.

| Key | Action |
| --- | --- |
| Up / Down or Ctrl+P / Ctrl+N | Select a result |
| Page Up / Page Down | Scroll the selected command's details |
| F1 | Open the selected command's local man page (if installed) |
| F2 | Open the selected command in the installed TLDR client |
| Esc / Ctrl+C | Quit |

At narrower terminal widths, results appear above the details instead of next
to them. Examples are displayed but never executed. The man and TLDR buttons
explicitly launch documentation viewers; search itself does not launch commands.

The legacy Bash program remains available with `./linux-explorer grep` and still
provides its installed-command lookup, menus and online cheat-sheet option.

## Architecture

```text
cmd/linux-explorer/     application entry point and direct CLI commands
internal/tui/           Bubble Tea + Bubbles + Lip Gloss interface
internal/reference/     reusable entry model, SQLite and ranked FTS5 search
internal/catalog/       embedded Linux JSON dictionary
```

The reference engine has no Linux-specific code or terminal dependency. The
`Entry` structure uses a domain (linux, go, python, rust), kind, stable ID,
name, category, summary, details, usage, argument notes, keywords, related
names, safety notes, and source. CodeLex can extract this package to a shared
module once both applications are stable; no cross-repository dependency is
introduced yet.

At startup the app builds a small in-memory SQLite table and FTS5 index from
the embedded JSON. It does not create or overwrite `commands.txt` or any
database in the current directory. Catalog edits are picked up at the next
build. No vectors, neural models, LLMs or network calls participate in search.

Search removes common filler words, expands selected synonyms, supports
word-prefix matches and uses FTS5's English Porter stemmer and weighted BM25
ranking. Exact entry names have priority. Terms are quoted and passed as SQL
parameters, not interpolated as SQL or raw FTS syntax. This is deterministic
retrieval, not unrestricted natural-language understanding. A longer query
may need to be shortened.

## Adding an entry

Edit `internal/catalog/linux.json` and add a record matching its existing
structure. Give it a unique `linux:command` ID, a plain-language definition,
a real example, argument notes, common search terms, and a specific safety
note. Rebuild after edits. The starter catalog includes only curated commands;
it is not a list of everything installed on the machine. Some related names
are not indexed yet and some commands require optional packages.

## Tester checklist

- `go mod tidy`, `go build`, `go test ./...`, and `go vet ./...` complete.
- `show df` prints its explanation, example and safety note.
- `search "find large files"` includes find, du and ncdu.
- `search "what is eating up all my hard drive space?"` includes df and du.
- `search "delete a folder"` includes rmdir and a destructive-operation warning.
- Exact `df` is ranked first for a search of `df`.
- Unknown terms produce a friendly no-match message.
- Typing, replacing a query, arrow navigation, scrolling, resize (wide and
  narrow), and quitting work in the TUI.
- F1/F2 either open documentation or show an informative unavailable message.
- Search runs offline without writing to the current directory.
- Legacy Bash source and packaging remain unchanged.

The first preview is intentionally limited to curated reference content.
Favorites, distro filters, automatic man-page indexing, package inventory,
are future work. The project owner built and tested this preview locally and
reported successful search checks and unit tests. Automated CI verification
is not yet configured for the Go preview.
