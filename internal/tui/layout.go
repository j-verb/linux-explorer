package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/j-verb/linux-explorer/internal/reference"
)

var (
	brandStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#087853", Dark: "#54D6A1"})
	mutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#52616D", Dark: "#A1AEBB"})
	borderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#A7B5BC", Dark: "#405261"})
	sectionStyle  = brandStyle
	selectedStyle = lipgloss.NewStyle().Bold(true).
			Foreground(lipgloss.AdaptiveColor{Light: "#123A48", Dark: "#E8F7FF"}).
			Background(lipgloss.AdaptiveColor{Light: "#D9EAF0", Dark: "#20475D"})
	codeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#1B3547", Dark: "#DAE8F2"}).
			Background(lipgloss.AdaptiveColor{Light: "#EDF2F5", Dark: "#17232E"})
	noteStyle = lipgloss.NewStyle().
			Foreground(lipgloss.AdaptiveColor{Light: "#8A5115", Dark: "#F4C77D"})
)

// layout measures content in terminal cells. Bordered panels allocate four
// horizontal cells for edges and spacing and two rows for their borders.
type layout struct {
	sideBySide bool
	compact    bool
	leftWidth  int
	rightWidth int
	listRows   int
	detailRows int
}

func (m Model) geometry() layout {
	w, h := max(1, m.width), max(1, m.height)
	compact := w < 45 || h < 18
	// Title, search and footer. The bordered search is three rows.
	chrome := 5
	if compact {
		chrome = 3
	}
	body := max(1, h-chrome)
	l := layout{compact: compact, leftWidth: w, rightWidth: w}
	if !compact && w >= 78 {
		l.sideBySide = true
		l.leftWidth = min(42, max(27, w*35/100))
		l.rightWidth = w - l.leftWidth - 1
		l.listRows = max(1, body-2)
		l.detailRows = l.listRows
		return l
	}

	edges := 4
	if compact {
		edges = 2 // one heading for each unbordered panel
	}
	available := max(2, body-edges)
	l.listRows = max(1, min(4, available/3))
	l.detailRows = max(1, available-l.listRows)
	return l
}

func (l layout) innerWidth(width int) int {
	if l.compact {
		return max(1, width)
	}
	return max(1, width-4)
}

func (m Model) wide() bool { return m.geometry().sideBySide }

func (m *Model) resize() {
	l := m.geometry()
	if l.compact {
		m.input.Prompt = "Search › "
	} else {
		m.input.Prompt = "› "
	}
	m.input.Width = max(1, l.innerWidth(m.width)-lipgloss.Width(m.input.Prompt)-1)
	m.detail.Width = l.innerWidth(l.rightWidth)
	m.detail.Height = l.detailRows
	m.refreshDetail()
}

// Fit styled text to a single terminal row without adding another line.
func fitRow(s string, width int) string {
	width = max(1, width)
	s = lipgloss.NewStyle().MaxWidth(width).MaxHeight(1).Render(s)
	return s + strings.Repeat(" ", max(0, width-lipgloss.Width(s)))
}

// Ellipsize unstyled names by display width rather than byte or rune count.
func shorten(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	var b strings.Builder
	n := 0
	for _, r := range s {
		size := lipgloss.Width(string(r))
		if n+size > width-1 {
			break
		}
		b.WriteRune(r)
		n += size
	}
	return b.String() + "…"
}

// drawPanel has a measured outer width and a fixed number of content rows.
func drawPanel(width, rows int, heading, content string, compact bool) string {
	width = max(1, width)
	lines := strings.Split(content, "\n")
	result := make([]string, 0, rows+2)
	if compact {
		result = append(result, fitRow(sectionStyle.Render(shorten(heading, width)), width))
	} else {
		heading = shorten(heading, width-6)
		fill := strings.Repeat("─", max(0, width-5-lipgloss.Width(heading)))
		result = append(result, borderStyle.Render("╭─ ")+sectionStyle.Render(heading)+borderStyle.Render(" "+fill+"╮"))
	}
	for i := 0; i < rows; i++ {
		line := ""
		if i < len(lines) {
			line = lines[i]
		}
		if compact {
			result = append(result, fitRow(line, width))
		} else {
			result = append(result, borderStyle.Render("│")+" "+fitRow(line, width-4)+" "+borderStyle.Render("│"))
		}
	}
	if !compact {
		result = append(result, borderStyle.Render("╰"+strings.Repeat("─", width-2)+"╯"))
	}
	return strings.Join(result, "\n")
}

// hardWrap preserves spaces and every character of a code sample. A long
// line wraps at the viewport boundary instead of disappearing off screen.
func hardWrap(line string, width int) []string {
	width = max(1, width)
	line = strings.ReplaceAll(line, "\t", "    ")
	var rows []string
	var b strings.Builder
	n := 0
	for _, r := range line {
		size := lipgloss.Width(string(r))
		if n > 0 && n+size > width {
			rows = append(rows, b.String())
			b.Reset()
			n = 0
		}
		b.WriteRune(r)
		n += size
	}
	return append(rows, b.String())
}

func codeBlock(s string, width int) string {
	var rows []string
	for _, line := range strings.Split(s, "\n") {
		for _, part := range hardWrap(line, max(1, width-2)) {
			rows = append(rows, codeStyle.Width(width).Render(" "+part))
		}
	}
	return strings.Join(rows, "\n")
}

func wrapText(s string, width int) string {
	width = max(1, width)
	// Prose gets word wrapping; long identifiers and URLs must also remain
	// readable when no whitespace provides an appropriate break.
	var rows []string
	for _, line := range strings.Split(s, "\n") {
		wrapped := lipgloss.NewStyle().Width(width).Render(line)
		for _, part := range strings.Split(wrapped, "\n") {
			rows = append(rows, hardWrap(strings.TrimRight(part, " "), width)...)
		}
	}
	return strings.Join(rows, "\n")
}

// Prioritize the command example instead of making users scroll past long prose.
func entryDetail(e reference.Entry, width int, compact bool) string {
	rows := []string{brandStyle.Render(wrapText(e.Name, width))}
	if compact && lipgloss.Width(e.Name+" · "+e.Category) <= width {
		rows[0] += mutedStyle.Render(" · " + e.Category)
	} else {
		rows = append(rows, mutedStyle.Render(wrapText(e.Category, width)))
	}
	rows = append(rows, wrapText(e.Summary, width))
	if e.Usage != "" {
		if !compact {
			rows = append(rows, "")
		}
		rows = append(rows, sectionStyle.Render("Example"), codeBlock(e.Usage, width))
	}
	if e.Risk != "" {
		rows = append(rows, "", noteStyle.Render(wrapText("Safety: "+e.Risk, width)))
	}
	if len(e.Arguments) > 0 {
		rows = append(rows, "", sectionStyle.Render("Arguments"))
		for _, arg := range e.Arguments {
			rows = append(rows, wrapText("• "+arg, width))
		}
	}
	if e.Details != "" {
		rows = append(rows, "", sectionStyle.Render("Details"), wrapText(e.Details, width))
	}
	if len(e.Related) > 0 {
		rows = append(rows, "", sectionStyle.Render("Related"), wrapText(strings.Join(e.Related, ", "), width))
	}
	if e.Source != "" {
		rows = append(rows, "", sectionStyle.Render("Documentation"), mutedStyle.Render(wrapText(e.Source, width)))
	}
	return strings.Join(rows, "\n")
}

func (m *Model) refreshDetail() {
	m.detail.GotoTop()
	width := max(1, m.detail.Width)
	switch {
	case m.err != nil:
		m.detail.SetContent(noteStyle.Render(wrapText(m.err.Error(), width)))
	case len(m.results) == 0:
		m.detail.SetContent(mutedStyle.Render(wrapText("No matches. Try fewer words or a command name.", width)))
	default:
		m.detail.SetContent(entryDetail(m.results[m.selected], width, m.geometry().compact))
	}
}

func (m Model) resultContent(l layout) string {
	width := l.innerWidth(l.leftWidth)
	start := max(0, m.selected-l.listRows+1)
	end := min(len(m.results), start+l.listRows)
	rows := make([]string, 0, l.listRows)
	for pos := start; pos < end; pos++ {
		entry := m.results[pos]
		name := shorten(entry.Name, width-2)
		row := "  " + name
		if pos == m.selected {
			row = "› " + name
		}
		// Keep command names primary; show categories in spare horizontal space.
		category := entry.Category
		spare := width - lipgloss.Width(row) - lipgloss.Width(category)
		if l.sideBySide && spare >= 2 {
			row += strings.Repeat(" ", spare)
			if pos == m.selected {
				row += category
			} else {
				row += mutedStyle.Render(category)
			}
		}
		if pos == m.selected {
			row = selectedStyle.Width(width).Render(row)
		}
		rows = append(rows, row)
	}
	if len(m.results) == 0 {
		return mutedStyle.Render("No results")
	}
	return strings.Join(rows, "\n")
}

func (m Model) View() string {
	if m.width < 35 || m.height < 12 {
		return "Linux Explorer — enlarge terminal to at least 35×12. Esc quits."
	}
	l := m.geometry()
	header := brandStyle.Render("Linux Explorer")
	if m.width >= 50 {
		header += "  " + mutedStyle.Render("Offline command dictionary")
	}
	search := fitRow(m.input.View(), m.width)
	if !l.compact {
		search = drawPanel(m.width, 1, "Search", m.input.View(), false)
	}
	resultHeading := fmt.Sprintf("Results · %d", len(m.results))
	if len(m.results) > 0 {
		resultHeading = fmt.Sprintf("Results · %d/%d", m.selected+1, len(m.results))
	}
	if len(m.results) == resultLimit {
		resultHeading += "+"
	}
	left := drawPanel(l.leftWidth, l.listRows, resultHeading, m.resultContent(l), l.compact)
	right := drawPanel(l.rightWidth, l.detailRows, "Reference", m.detail.View(), l.compact)
	body := left + "\n" + right
	if l.sideBySide {
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
	}
	footer := "↑↓ Select  ·  PgUp/PgDn Scroll  ·  F1 man  ·  F2 tldr  ·  Esc Quit"
	if m.width < 68 {
		footer = "↑↓ · PgUp/Dn · F1 man · F2 tldr · Esc"
	}
	if m.width < 42 {
		footer = "↑↓ PgUp/Dn F1 man F2 tldr Esc"
	}
	footerText := mutedStyle.Render(footer)
	if m.notice != "" {
		footerText = noteStyle.Render(shorten(m.notice, m.width))
	}
	return strings.Join([]string{
		fitRow(header, m.width),
		search,
		body,
		fitRow(footerText, m.width),
	}, "\n")
}
