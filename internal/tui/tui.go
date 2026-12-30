// Package tui presents reference entries without executing their examples.
package tui

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/j-verb/linux-explorer/internal/reference"
)

const resultLimit = 500

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("42"))
	faintStyle   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "240", Dark: "245"})
	activeStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("231")).Background(lipgloss.Color("24"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "130", Dark: "214"})
)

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
	input.Prompt = "Search: "
	input.Placeholder = "find large files"
	input.CharLimit = 512
	input.Width = 65
	input.Focus()
	m := Model{index: index, input: input, detail: viewport.New(60, 15), width: 100, height: 25}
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

func (m Model) wide() bool { return m.width >= 85 }

func (m Model) listWidth() int {
	if !m.wide() {
		return max(1, m.width-2)
	}
	return min(32, m.width/3)
}

func (m Model) listHeight() int {
	if m.wide() {
		return max(1, m.height-7)
	}
	return min(5, max(1, (m.height-8)/3))
}

func (m *Model) resize() {
	m.input.Width = max(1, min(70, m.width-11))
	width := max(1, m.width-2)
	height := max(1, m.height-8-m.listHeight())
	if m.wide() {
		width = max(1, m.width-m.listWidth()-4)
		height = max(1, m.height-7)
	}
	m.detail.Width = width
	m.detail.Height = height
	m.refreshDetail()
}

func (m *Model) refreshDetail() {
	m.detail.GotoTop()
	if m.err != nil || len(m.results) == 0 {
		m.detail.SetContent("")
		return
	}
	e := m.results[m.selected]
	wrap := lipgloss.NewStyle().Width(max(1, m.detail.Width))
	lines := []string{
		titleStyle.Render(e.Name),
		faintStyle.Render(e.Category + " · " + e.Kind),
		"",
		e.Summary,
		e.Details,
		"",
		titleStyle.Render("Example"),
		e.Usage,
	}
	if len(e.Arguments) > 0 {
		lines = append(lines, "", titleStyle.Render("Arguments"))
		for _, arg := range e.Arguments {
			lines = append(lines, "• "+arg)
		}
	}
	if e.Risk != "" {
		lines = append(lines, "", warningStyle.Render("Safety: "+e.Risk))
	}
	if len(e.Related) > 0 {
		lines = append(lines, "", "Related: "+strings.Join(e.Related, ", "))
	}
	if e.Source != "" {
		lines = append(lines, "Reference: "+e.Source)
	}
	var rendered []string
	for _, line := range lines {
		rendered = append(rendered, wrap.Render(line))
	}
	m.detail.SetContent(strings.Join(rendered, "\n"))
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil
	case viewerDone:
		if msg.err != nil {
			m.notice = "Reference viewer: " + msg.err.Error()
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

func (m Model) View() string {
	if m.width < 35 || m.height < 12 {
		return "Linux Explorer — enlarge terminal to at least 35×12. Esc quits."
	}
	header := titleStyle.Render("Linux Explorer") + "  " + faintStyle.Render("Offline command dictionary")
	if m.width < 55 {
		header = titleStyle.Render("Linux Explorer")
	}
	heading := fmt.Sprintf("%d result(s)", len(m.results))
	if len(m.results) == resultLimit {
		heading += " (limit reached)"
	}
	if m.err != nil {
		heading = warningStyle.Render(m.err.Error())
	} else if len(m.results) == 0 {
		heading = "No matches. Try fewer words or a command name."
	}

	start := 0
	n := m.listHeight()
	if m.selected >= n {
		start = m.selected - n + 1
	}
	end := min(len(m.results), start+n)
	rows := make([]string, 0, n)
	for pos := start; pos < end; pos++ {
		name := m.results[pos].Name
		if pos == m.selected {
			name = activeStyle.Render("> " + name)
		} else {
			name = "  " + name
		}
		rows = append(rows, name)
	}
	for len(rows) < n {
		rows = append(rows, "")
	}
	list := lipgloss.NewStyle().Width(m.listWidth()).Height(n).Render(strings.Join(rows, "\n"))
	body := list + "\n" + m.detail.View()
	if m.wide() {
		body = lipgloss.JoinHorizontal(lipgloss.Top, list, "  ", m.detail.View())
	}
	footer := "↑↓ Select · PgUp/PgDn Details · F1 man · F2 tldr · Esc Quit"
	if m.width < 65 {
		footer = "↑↓ Select · PgUp/PgDn · Esc Quit"
	}
	if m.notice != "" {
		footer = m.notice
	}
	footer = lipgloss.NewStyle().MaxWidth(m.width - 1).Render(footer)
	return strings.Join([]string{header, m.input.View(), heading, body, faintStyle.Render(footer)}, "\n")
}
