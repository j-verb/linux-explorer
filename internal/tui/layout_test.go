package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/linux-explorer/internal/catalog"
	"github.com/j-verb/linux-explorer/internal/reference"
)

func TestPanelLayoutFitsTerminal(t *testing.T) {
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
	for _, query := range []string{"df", "find large files", "tmux", "pg_dump", "zzzznotfound"} {
		m.input.SetValue(query)
		m.refreshResults()
		for _, size := range []struct{ width, height int }{
			{120, 32}, {100, 25}, {85, 24}, {78, 18}, {60, 24}, {55, 20}, {45, 18}, {40, 20}, {35, 12},
		} {
			next, _ := m.Update(tea.WindowSizeMsg{Width: size.width, Height: size.height})
			m = next.(Model)
			view := m.View()
			if lipgloss.Width(view) > size.width || lipgloss.Height(view) > size.height {
				t.Errorf("%q at %dx%d: view overflow %dx%d", query, size.width, size.height, lipgloss.Width(view), lipgloss.Height(view))
			}
			for _, text := range []string{"Linux Explorer", "Results", "Reference", "F1 man", "F2 tldr", "Esc"} {
				if !strings.Contains(view, text) {
					t.Errorf("%q at %dx%d: missing %q", query, size.width, size.height, text)
				}
			}
			if query == "df" && size.width >= 100 && size.height >= 25 {
				for _, text := range []string{"Example", "df -h", "Safety:", "Storage"} {
					if !strings.Contains(view, text) {
						t.Errorf("primary reference content missing %q", text)
					}
				}
			}
			if query == "zzzznotfound" && !strings.Contains(view, "No matches") {
				t.Errorf("missing no-match status")
			}
		}
	}
	next, _ := m.Update(viewerDone{err: errors.New("viewer unavailable")})
	m = next.(Model)
	if !strings.Contains(m.View(), "viewer unavailable") {
		t.Fatal("missing viewer status")
	}
}
func TestCodeWrapKeepsEveryCharacter(t *testing.T) {
	const command = "  find . -type f -name '*.txt' -print0"
	rows := hardWrap(command, 10)
	if strings.Join(rows, "") != command {
		t.Fatal("code wrapping changed sample")
	}
	for _, row := range rows {
		if lipgloss.Width(row) > 10 {
			t.Fatal("wrapped command exceeds width")
		}
	}
}
