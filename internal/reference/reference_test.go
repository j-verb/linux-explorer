package reference_test

import (
	"context"
	"testing"

	"github.com/j-verb/linux-explorer/internal/catalog"
	"github.com/j-verb/linux-explorer/internal/reference"
)

func TestSearch(t *testing.T) {
	ctx := context.Background()
	entries, err := catalog.Linux()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	for _, tc := range []struct {
		query      string
		want       string
		exactFirst bool
	}{
		{"df", "df", true},
		{"DF", "df", true},
		{"find large files", "find", false},
		{"what is eating up all my hard drive space?", "du", false},
		{"what is eating up all my hard drive space?", "df", false},
		{"delete a folder", "rmdir", false},
		{"show logs", "journalctl", false},
		{"download a file", "wget", false},
		{"disk cap", "df", false},
		{"tmux", "tmux", true},
		{"psql", "psql", true},
		{"g++", "g++", true},
		{"find filename", "locate", false},
		{"current working directory", "pwd", false},
		{"create temporary directory", "mktemp", false},
		{"file checksum", "sha256sum", false},
		{"parse json", "jq", false},
		{"list database tables", "psql", false},
		{"list database tables", "sqlite3", false},
		{"attach terminal session", "tmux", false},
		{"dns lookup", "dig", false},
		{"inspect cpu cores", "lscpu", false},
		{"list installed packages", "dpkg-query", false},
		{"shell alias", "alias", false},
		{"postgresql database backup", "pg_dump", false},
		{"disk partition table", "fdisk", false},
		{"copy remote file", "scp", false},
	} {
		t.Run(tc.query+"-"+tc.want, func(t *testing.T) {
			got, err := idx.Search(ctx, tc.query, "linux", 50)
			if err != nil {
				t.Fatal(err)
			}
			for j, e := range got {
				if e.Name == tc.want && (!tc.exactFirst || j == 0) {
					return
				}
			}
			t.Errorf("expected %s (first=%t), got %+v", tc.want, tc.exactFirst, got)
		})
	}
}

func TestLimitsAndLiteralInput(t *testing.T) {
	ctx := context.Background()
	entries, err := catalog.Linux()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()

	for _, q := range []string{"unmatchedzzzz", "!!!", `" OR (NOT*) unmatchedzzzz`, "how do I"} {
		got, err := idx.Search(ctx, q, "linux", 10)
		if err != nil || len(got) != 0 {
			t.Errorf("query %q: expected no results and no error, got %d, %v", q, len(got), err)
		}
	}
	got, err := idx.Search(ctx, "", "linux", 5)
	if err != nil || len(got) != 5 {
		t.Fatalf("browse: %d results, %v", len(got), err)
	}
	if _, err = idx.Search(ctx, "", "linux", 0); err == nil {
		t.Error("invalid limit should fail")
	}
	got, err = idx.Search(ctx, "df", "rust", 10)
	if err != nil || len(got) != 0 {
		t.Fatal("domain filter failed")
	}
}

func TestGenericDomains(t *testing.T) {
	ctx := context.Background()
	entries := []reference.Entry{
		{ID: "go:os.ReadFile", Domain: "go", Kind: "function", Name: "os.ReadFile", Summary: "Read a file", Keywords: []string{"read file"}},
		{ID: "rust:std::fs::read", Domain: "rust", Kind: "function", Name: "std::fs::read", Summary: "Read a file"},
	}
	idx, err := reference.New(ctx, entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	got, err := idx.Search(ctx, "read file", "", 10)
	if err != nil || len(got) != 2 {
		t.Fatalf("cross-domain search: %v, %v", got, err)
	}
	got, err = idx.Search(ctx, "os.ReadFile", "go", 10)
	if err != nil || len(got) != 1 || got[0].ID != entries[0].ID {
		t.Fatalf("qualified name: %v, %v", got, err)
	}
}

func TestDuplicateIDRejected(t *testing.T) {
	e := reference.Entry{ID: "same", Domain: "linux", Name: "one", Summary: "test"}
	idx, err := reference.New(context.Background(), []reference.Entry{e, e})
	if err == nil {
		idx.Close()
		t.Fatal("duplicate IDs must fail")
	}
}
