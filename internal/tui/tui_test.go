package tui

import (
	"context"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/j-verb/linux-explorer/internal/catalog"
	"github.com/j-verb/linux-explorer/internal/reference"
)

func TestNavigationAndSearch(t *testing.T) {
	entries, err := catalog.Linux()
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reference.New(context.Background(), entries)
	if err != nil {
		t.Fatal(err)
	}
	defer idx.Close()
	m := New(idx)
	update := func(msg tea.Msg) {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	update(tea.WindowSizeMsg{Width: 100, Height: 25})
	if len(m.results) != len(entries) || m.selected != 0 {
		t.Fatalf("expected all %d entries and initial selection; got %d", len(entries), len(m.results))
	}
	update(tea.KeyMsg{Type: tea.KeyDown})
	if m.selected != 1 {
		t.Fatal("down should advance the selection")
	}
	update(tea.KeyMsg{Type: tea.KeyUp})
	if m.selected != 0 {
		t.Fatal("up should restore the selection")
	}
	update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("df")})
	if m.err != nil || len(m.results) == 0 || m.results[0].Name != "df" {
		t.Fatalf("expected df first, got %v, %v", m.results, m.err)
	}
	if !strings.Contains(m.View(), "df") {
		t.Fatal("expected selected command to appear in view")
	}
	update(tea.WindowSizeMsg{Width: 20, Height: 10})
	if !strings.Contains(m.View(), "enlarge terminal") {
		t.Fatal("small terminal should have a resize message")
	}
	update(tea.WindowSizeMsg{Width: 55, Height: 20})
	if m.wide() {
		t.Fatal("expected stacked layout")
	}
	update(tea.KeyMsg{Type: tea.KeyCtrlU})
	update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("zzzznotfound")})
	if m.err != nil || len(m.results) != 0 || !strings.Contains(m.View(), "No matches") {
		t.Fatal("expected empty results")
	}
	// Navigation with zero matches must be safe.
	update(tea.KeyMsg{Type: tea.KeyDown})
	update(tea.KeyMsg{Type: tea.KeyUp})
}
