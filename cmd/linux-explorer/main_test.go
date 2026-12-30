package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestNoninteractiveCommands(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"help"}, "Interactive search"},
		{[]string{"show", "df"}, "df -h"},
		{[]string{"df"}, "df -h"},
		{[]string{"search", "find large files"}, "find . -type f -size +100M"},
		{[]string{"list"}, "journalctl"},
		{[]string{"list"}, "sqlite3"},
		{[]string{"show", "tmux"}, "list-sessions"},
		{[]string{"show", "pg_dump"}, "practice.dump"},
		{[]string{"search", "zzzzdoesnotexist"}, "No matches"},
	} {
		var out bytes.Buffer
		err := run(tc.args, &out)
		if err != nil || !strings.Contains(out.String(), tc.want) {
			t.Errorf("%v: %v; output=%q", tc.args, err, out.String())
		}
	}
}
func TestBadArguments(t *testing.T) {
	for _, args := range [][]string{{"search"}, {"show"}, {"show", "not-a-real-command"}, {"list", "extra"}} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil {
			t.Errorf("expected error for %v", args)
		}
	}
}

func TestListIncludesWholeCatalog(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(out.String(), "\n"); lines < 227 {
		t.Fatalf("expected all 227+ commands, got %d", lines)
	}
}
