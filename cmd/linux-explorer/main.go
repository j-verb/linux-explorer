package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/j-verb/linux-explorer/internal/catalog"
	"github.com/j-verb/linux-explorer/internal/reference"
	"github.com/j-verb/linux-explorer/internal/tui"
)

const usage = `Linux Explorer — offline command dictionary

Usage:
  linux-explorer                  Interactive search
  linux-explorer search WORDS...  Print matching entries
  linux-explorer show NAME        Print one command's reference
  linux-explorer list             List available commands
  linux-explorer help             Show this help

Examples:
  linux-explorer search "find large files"
  linux-explorer show df
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "linux-explorer:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "help", "--help", "-h":
			_, err := fmt.Fprint(out, usage)
			return err
		case "search":
			if len(args) < 2 || strings.TrimSpace(strings.Join(args[1:], " ")) == "" {
				return fmt.Errorf("search requires a nonempty query")
			}
		case "show":
			if len(args) != 2 || strings.TrimSpace(args[1]) == "" {
				return fmt.Errorf("show requires exactly one command name")
			}
		case "list":
			if len(args) != 1 {
				return fmt.Errorf("list takes no arguments")
			}
		default:
			// Keep command-name lookup familiar; unlike the legacy script it
			// prints a reference instead of starting the per-command menu.
			if len(args) != 1 {
				return fmt.Errorf("unknown arguments; see --help")
			}
			args = []string{"show", args[0]}
		}
	}

	ctx := context.Background()
	entries, err := catalog.Linux()
	if err != nil {
		return err
	}
	index, err := reference.New(ctx, entries)
	if err != nil {
		return err
	}
	defer index.Close()

	if len(args) == 0 {
		_, err := tea.NewProgram(tui.New(index), tea.WithAltScreen(), tea.WithOutput(out)).Run()
		return err
	}

	switch args[0] {
	case "list":
		for _, e := range entries {
			if _, err := fmt.Fprintf(out, "%-12s %s\n", e.Name, e.Summary); err != nil {
				return err
			}
		}
	case "show":
		for _, e := range entries {
			if strings.EqualFold(e.Name, args[1]) {
				return writeEntry(out, e)
			}
		}
		return fmt.Errorf("no reference for %q; try search or the legacy man-page lookup", args[1])
	case "search":
		results, err := index.Search(ctx, strings.Join(args[1:], " "), "linux", 20)
		if err != nil {
			return err
		}
		if len(results) == 0 {
			_, err := fmt.Fprintln(out, "No matches. Try fewer words or another term.")
			return err
		}
		for _, e := range results {
			if _, err := fmt.Fprintf(out, "%-12s %s\n  %s\n  Example: %s\n  Safety: %s\n\n", e.Name, e.Category, e.Summary, e.Usage, e.Risk); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeEntry(out io.Writer, e reference.Entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s\n%s\n\n%s\n\nExample:\n  %s\n", e.Name, e.Category, e.Summary, e.Details, e.Usage)
	if len(e.Arguments) != 0 {
		b.WriteString("\nArguments:\n")
		for _, arg := range e.Arguments {
			fmt.Fprintf(&b, "  %s\n", arg)
		}
	}
	fmt.Fprintf(&b, "\nSafety: %s\nRelated: %s\nReference: %s\n", e.Risk, strings.Join(e.Related, ", "), e.Source)
	_, err := fmt.Fprint(out, b.String())
	return err
}
