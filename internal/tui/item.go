package tui

import (
	"fmt"
	"io"
	"strings"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/omerbayar/wes/internal/core"
)

var (
	dirStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Bold(true)
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF79C6")).Bold(true)
	linkStyle     = lipgloss.NewStyle().Italic(true)
	columnStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
)

// Column widths, in terminal cells.
const (
	cursorWidth = 2  // "> "
	gapWidth    = 2  // space between columns
	sizeWidth   = 9  // widest is "1023.9 KB"
	dateWidth   = 16 // "2006-01-02 15:04"
	minNameCols = 12 // below this, size and date are dropped
)

// item adapts core.Entry to the list.Item interface. core.Entry is embedded,
// so item.Name, item.IsDir, ... work directly.
type item struct{ core.Entry }

// FilterValue is the text the "/" search matches against.
func (i item) FilterValue() string { return i.Name }

// delegate draws one list row per entry. It implements list.ItemDelegate.
type delegate struct{}

func (delegate) Height() int                         { return 1 }
func (delegate) Spacing() int                        { return 0 }
func (delegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }
func (delegate) Render(w io.Writer, m list.Model, index int, li list.Item) {
	if it, ok := li.(item); ok {
		fmt.Fprint(w, renderRow(it.Entry, index == m.Index(), m.Width()))
	}
}

// renderRow lays out one entry as "> name   size   date", exactly width cells
// wide. On narrow terminals only the name is shown.
func renderRow(e core.Entry, selected bool, width int) string {
	name := e.Name
	if e.IsDir {
		name += "/"
	}

	nameStyle := lipgloss.NewStyle()
	switch {
	case selected:
		nameStyle = selectedStyle
	case e.IsDir:
		nameStyle = dirStyle
	}
	if e.IsSymlink {
		nameStyle = nameStyle.Inherit(linkStyle)
	}

	prefix := "  "
	if selected {
		prefix = selectedStyle.Render("> ")
	}

	nameCols := width - cursorWidth - 2*gapWidth - sizeWidth - dateWidth
	if nameCols < minNameCols {
		return prefix + nameStyle.Render(ansi.Truncate(name, max(1, width-cursorWidth), "…"))
	}

	name = ansi.Truncate(name, nameCols, "…")
	pad := strings.Repeat(" ", nameCols-ansi.StringWidth(name))

	size := "-"
	if !e.IsDir {
		size = formatSize(e.Size)
	}
	date := ""
	if !e.ModTime.IsZero() {
		date = e.ModTime.Local().Format("2006-01-02 15:04")
	}
	gap := strings.Repeat(" ", gapWidth)
	columns := fmt.Sprintf("%*s%s%-*s", sizeWidth, size, gap, dateWidth, date)

	return prefix + nameStyle.Render(name) + pad + gap + columnStyle.Render(columns)
}

// formatSize turns a byte count into a short human-readable string
// using 1024-based units: 512 B, 1.5 KB, 23.4 MB.
func formatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	value, exp := float64(n)/unit, 0
	for value >= unit && exp < 3 {
		value /= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", value, "KMGT"[exp])
}
