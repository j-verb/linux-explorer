// Package reference indexes curated documentation with SQLite FTS5.
// It is intentionally independent of the terminal UI and Linux.
package reference

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	_ "modernc.org/sqlite"
)

// Entry is the portable dictionary record. Domain can be linux, go, python, rust, etc.
type Entry struct {
	ID        string   `json:"id"`
	Domain    string   `json:"domain"`
	Kind      string   `json:"kind"`
	Name      string   `json:"name"`
	Category  string   `json:"category"`
	Summary   string   `json:"summary"`
	Details   string   `json:"details"`
	Usage     string   `json:"usage"`
	Arguments []string `json:"arguments"`
	Keywords  []string `json:"keywords"`
	Related   []string `json:"related"`
	Risk      string   `json:"risk"`
	Source    string   `json:"source"`
}

type Index struct {
	db *sql.DB
}

// New builds an in-memory database from the supplied records. A fresh database
// means shipped data changes take effect immediately without migration or writes
// to the user's current directory.
func New(ctx context.Context, entries []Entry) (*Index, error) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	// An in-memory database belongs to its connection.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if err := populate(ctx, db, entries); err != nil {
		db.Close()
		return nil, err
	}
	return &Index{db: db}, nil
}

func populate(ctx context.Context, db *sql.DB, entries []Entry) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	queries := []string{
		`CREATE TABLE entries (
			rowid INTEGER PRIMARY KEY,
			id TEXT NOT NULL UNIQUE,
			domain TEXT NOT NULL,
			name TEXT NOT NULL,
			entry_json TEXT NOT NULL
		)`,
		`CREATE VIRTUAL TABLE entry_fts USING fts5(
			name, category, summary, details, keywords,
			tokenize='porter unicode61'
		)`,
	}
	for _, q := range queries {
		if _, err := tx.ExecContext(ctx, q); err != nil {
			return fmt.Errorf("initialize reference index (SQLite FTS5 required): %w", err)
		}
	}
	for _, e := range entries {
		if strings.TrimSpace(e.ID) == "" || strings.TrimSpace(e.Domain) == "" ||
			strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Summary) == "" {
			return fmt.Errorf("invalid entry: id, domain, name and summary required (%q)", e.ID)
		}
		b, err := json.Marshal(e)
		if err != nil {
			return err
		}
		result, err := tx.ExecContext(ctx,
			"INSERT INTO entries(id, domain, name, entry_json) VALUES(?, ?, ?, ?)",
			e.ID, e.Domain, e.Name, string(b))
		if err != nil {
			return fmt.Errorf("insert %s: %w", e.ID, err)
		}
		rowID, err := result.LastInsertId()
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			"INSERT INTO entry_fts(rowid, name, category, summary, details, keywords) VALUES(?, ?, ?, ?, ?, ?)",
			rowID, e.Name, e.Category, e.Summary, e.Details, strings.Join(e.Keywords, " "))
		if err != nil {
			return fmt.Errorf("index %s: %w", e.ID, err)
		}
	}
	return tx.Commit()
}

func (i *Index) Close() error { return i.db.Close() }

// Search returns deterministic ranked results. Each meaningful term must
// match a word/prefix or a curated synonym. An empty query browses all records.
func (i *Index) Search(ctx context.Context, query, domain string, limit int) ([]Entry, error) {
	if limit <= 0 || limit > 500 {
		return nil, fmt.Errorf("limit must be between 1 and 500")
	}
	query = strings.TrimSpace(query)
	domain = strings.ToLower(strings.TrimSpace(domain))
	if query == "" {
		return i.collect(ctx, `SELECT entry_json FROM entries
			WHERE (? = '' OR domain = ?) ORDER BY name, domain, id LIMIT ?`,
			domain, domain, limit)
	}
	match, err := matchExpression(query)
	if err != nil {
		return nil, err
	}
	if match == "" {
		return []Entry{}, nil
	}
	return i.collect(ctx, `SELECT e.entry_json FROM entry_fts
		JOIN entries e ON e.rowid = entry_fts.rowid
		WHERE entry_fts MATCH ? AND (? = '' OR e.domain = ?)
		ORDER BY CASE WHEN lower(e.name) = lower(?) THEN 0 ELSE 1 END,
		         bm25(entry_fts, 12.0, 3.0, 5.0, 1.0, 4.0), e.name, e.domain, e.id
		LIMIT ?`, match, domain, domain, query, limit)
}

func (i *Index) collect(ctx context.Context, q string, args ...any) ([]Entry, error) {
	rows, err := i.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]Entry, 0)
	for rows.Next() {
		var data string
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var entry Entry
		if err := json.Unmarshal([]byte(data), &entry); err != nil {
			return nil, err
		}
		results = append(results, entry)
	}
	return results, rows.Err()
}

var stopWords = map[string]bool{
	"a": true, "an": true, "the": true, "how": true, "what": true,
	"is": true, "are": true, "do": true, "does": true, "i": true,
	"my": true, "me": true, "to": true, "of": true, "in": true,
	"on": true, "and": true, "all": true, "up": true, "for": true,
	"can": true, "you": true, "please": true, "with": true, "using": true,
	"it": true, "this": true, "that": true, "want": true, "need": true,
	"which": true, "show": true, "where": true,
}

var synonymGroups = [][]string{
	{"disk", "drive", "storage", "filesystem"},
	{"space", "capacity", "usage"},
	{"directory", "folder", "directories", "folders"},
	{"remove", "delete", "erase"},
	{"download", "fetch", "retrieve"},
	{"memory", "ram"},
	{"large", "big", "largest"},
	{"permission", "permissions", "mode"},
	{"search", "find", "locate"},
	{"network", "networking"},
	{"process", "processes", "task", "tasks"},
	{"log", "logs", "journal"},
}

// Each user token is reduced to letters and digits and then quoted. This keeps
// SQLite FTS operators (OR, NOT, parentheses, quotes, etc.) out of the grammar.
func matchExpression(query string) (string, error) {
	if len([]rune(query)) > 512 {
		return "", fmt.Errorf("search is too long (maximum 512 characters)")
	}
	normalized := strings.ToLower(query)
	normalized = strings.NewReplacer(
		"hard drive", "disk", "hard disk", "disk",
		"eating up", "usage", "taking up", "usage",
		"running out of", "usage", "what's", "what is",
	).Replace(normalized)
	words := strings.FieldsFunc(normalized, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
	groups := make([]string, 0, len(words))
	seen := map[string]bool{}
	for _, word := range words {
		if stopWords[word] || seen[word] {
			continue
		}
		seen[word] = true
		if len(groups) >= 24 {
			return "", fmt.Errorf("search has too many meaningful words (maximum 24)")
		}
		terms := []string{word}
		for _, synonyms := range synonymGroups {
			for _, synonym := range synonyms {
				if word == synonym {
					for _, alternate := range synonyms {
						if alternate != word {
							terms = append(terms, alternate)
						}
					}
					break
				}
			}
		}
		for j, term := range terms {
			terms[j] = `"` + term + `"*`
		}
		groups = append(groups, "("+strings.Join(terms, " OR ")+")")
	}
	return strings.Join(groups, " AND "), nil
}
