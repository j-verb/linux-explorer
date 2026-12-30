// Package tui presents reference entries without executing their examples.
package tui

import (
	"context"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/j-verb/linux-explorer/internal/reference"
)

const resultLimit = 500

type viewerDone struct{ err error }

type Model struct {
	index    *reference.Index
	input    textinput.Model
	detail   viewport.Model
	results  []reference.Entry
	selected int
	width    int
	height   int
	err      error
	notice   string
}

func New(index *reference.Index) Model {
	input := textinput.New()
	input.Prompt = "› "
	input.PromptStyle = brandStyle
	input.PlaceholderStyle = mutedStyle
	input.Placeholder = "What do you want to do? e.g. find large files"
	input.CharLimit = 512
	input.Width = 65
	input.Focus()
	m := Model{index: index, input: input, detail: viewport.New(1, 1), width: 100, height: 25}
	m.resize()
	m.refreshResults()
	return m
}

func (m Model) Init() tea.Cmd { return textinput.Blink }

func (m *Model) refreshResults() {
	m.results, m.err = m.index.Search(context.Background(), m.input.Value(), "linux", resultLimit)
	m.selected = 0
	m.notice = ""
	m.refreshDetail()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil
	case viewerDone:
		if msg.err != nil {
			m.notice = "Viewer: " + msg.err.Error()
		}
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			return m, tea.Quit
		case "up", "ctrl+p":
			if m.selected > 0 {
				m.selected--
				m.notice = ""
				m.refreshDetail()
			}
			return m, nil
		case "down", "ctrl+n":
			if m.selected+1 < len(m.results) {
				m.selected++
				m.notice = ""
				m.refreshDetail()
			}
			return m, nil
		case "pgup":
			m.detail.LineUp(max(1, m.detail.Height-1))
			return m, nil
		case "pgdown":
			m.detail.LineDown(max(1, m.detail.Height-1))
			return m, nil
		case "f1", "f2":
			if len(m.results) == 0 {
				return m, nil
			}
			tool := "man"
			if msg.String() == "f2" {
				tool = "tldr"
			}
			path, err := exec.LookPath(tool)
			if err != nil {
				m.notice = tool + " is not installed; use the built-in example."
				return m, nil
			}
			name := m.results[m.selected].Name
			if strings.HasPrefix(name, "-") || strings.ContainsAny(name, " \t\r\n") {
				m.notice = "This entry has no direct local viewer."
				return m, nil
			}
			// Pass a curated command name as an argument, never to a shell.
			return m, tea.ExecProcess(exec.Command(path, name), func(err error) tea.Msg {
				return viewerDone{err: err}
			})
		case "enter":
			return m, nil
		}
	}
	var cmd tea.Cmd
	before := m.input.Value()
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.refreshResults()
	}
	return m, cmd
}
