// Package tui implements wes's terminal user interface.
package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/paginator"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/omerbayar/wes/internal/core"
)

var (
	errStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF5555"))
	confirmStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F1FA8C")).Bold(true)
	statusStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#50FA7B"))
)

type model struct {
	list list.Model
	keys keyMap

	path       string       // directory being shown, absolute
	all        []core.Entry // every entry in path, hidden ones included
	showHidden bool

	pending *core.Entry // entry waiting for trash confirmation; nil if none
	status  string      // one-line feedback such as "Moved … to Trash"
	err     error       // last error, shown in the footer

	// trash moves a file to the trash. It is core.Trash, except in tests,
	// which swap in a fake so nothing reaches the real Trash.
	trash func(path string) error
}

// trashDoneMsg reports the result of a trash command that ran in the background.
type trashDoneMsg struct {
	dir, name string
	err       error
}

func newModel(path string) model {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}

	l := list.New(nil, delegate{}, 0, 0)
	l.KeyMap = listKeyMap()
	l.Paginator.Type = paginator.Arabic // "2/5" instead of a row of dots

	m := model{list: l, keys: newKeyMap(), path: abs, trash: core.Trash}
	m.list.Title = displayPath(abs)
	m.open(abs, "")
	m.updateHelp()
	return m
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.list.SetSize(msg.Width, msg.Height-1) // last line is our footer
		return m, nil

	case trashDoneMsg:
		m.trashDone(msg)
		return m, nil

	case tea.KeyPressMsg:
		if m.pending != nil {
			return m.confirmTrash(msg)
		}
		// While the user types a search, every key belongs to the search box.
		if m.list.FilterState() != list.Filtering {
			m.status, m.err = "", nil
			if m.handleKey(msg) {
				return m, nil
			}
		}
	}

	// Everything else (cursor movement, paging, search, quit) is the list's job.
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

// handleKey runs wes's own key bindings and reports whether msg was one of them.
func (m *model) handleKey(msg tea.KeyPressMsg) bool {
	switch {
	case key.Matches(msg, m.keys.Open):
		if e, ok := m.selected(); ok && e.IsDir {
			m.open(filepath.Join(m.path, e.Name), "")
		}
	case key.Matches(msg, m.keys.Back):
		if parent := filepath.Dir(m.path); parent != m.path {
			m.open(parent, filepath.Base(m.path))
		}
	case key.Matches(msg, m.keys.ToggleHidden):
		m.showHidden = !m.showHidden
		name := ""
		if e, ok := m.selected(); ok {
			name = e.Name
		}
		m.refresh(name, 0)
		m.updateHelp()
	case key.Matches(msg, m.keys.Trash):
		if e, ok := m.selected(); ok {
			m.pending = &e
		}
	default:
		return false
	}
	return true
}

// confirmTrash handles the key pressed after "Move … to Trash? (y/N)".
// Only y confirms; any other key cancels.
func (m model) confirmTrash(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	e := *m.pending
	m.pending = nil

	if msg.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if !key.Matches(msg, m.keys.Confirm) {
		m.status = "Cancelled"
		return m, nil
	}

	// Moving a big folder can take a moment, so run it as a tea.Cmd: Bubble
	// Tea calls the function in the background and delivers its result to
	// Update as a trashDoneMsg, keeping the screen responsive meanwhile.
	dir, trash := m.path, m.trash
	return m, func() tea.Msg {
		return trashDoneMsg{dir: dir, name: e.Name, err: trash(filepath.Join(dir, e.Name))}
	}
}

func (m *model) trashDone(msg trashDoneMsg) {
	if msg.err != nil {
		m.err = msg.err
		return
	}
	m.status = fmt.Sprintf("Moved %q to Trash", msg.name)
	if msg.dir != m.path {
		return // the user has moved on to another directory
	}
	entries, err := core.ListDir(m.path)
	if err != nil {
		m.err = err
		return
	}
	m.all = entries
	m.refresh("", m.list.Index()) // keep the cursor where the item was
}

// open switches the view to dir. If dir can't be read, the current listing
// stays and the error is shown in the footer. When selectName is in the new
// listing, the cursor is placed on it (used when going up a level).
func (m *model) open(dir, selectName string) {
	entries, err := core.ListDir(dir)
	if err != nil {
		m.err = err
		return
	}
	m.path, m.all, m.err = dir, entries, nil
	m.list.Title = displayPath(dir)
	m.refresh(selectName, 0)
}

// refresh rebuilds the list from m.all, leaving out hidden entries unless
// they are shown. The cursor goes to selectName if present, otherwise to
// index fallback (clamped to the list).
func (m *model) refresh(selectName string, fallback int) {
	m.list.ResetFilter()

	items := make([]list.Item, 0, len(m.all))
	sel := -1
	for _, e := range m.all {
		if e.Hidden() && !m.showHidden {
			continue
		}
		if e.Name == selectName {
			sel = len(items)
		}
		items = append(items, item{e})
	}
	if sel < 0 {
		sel = max(0, min(fallback, len(items)-1))
	}

	m.list.SetItems(items) // returns a command only while filtering, which we just reset
	m.list.Select(sel)
}

// updateHelp keeps the help line's "." entry in step with showHidden.
func (m *model) updateHelp() {
	if m.showHidden {
		m.keys.ToggleHidden.SetHelp(".", "hide hidden")
	} else {
		m.keys.ToggleHidden.SetHelp(".", "show hidden")
	}
	short, full := m.keys.shortHelp(), m.keys.fullHelp()
	m.list.AdditionalShortHelpKeys = func() []key.Binding { return short }
	m.list.AdditionalFullHelpKeys = func() []key.Binding { return full }
}

// selected returns the entry under the cursor, if any.
func (m model) selected() (core.Entry, bool) {
	it, ok := m.list.SelectedItem().(item)
	return it.Entry, ok
}

func (m model) View() tea.View {
	v := tea.NewView(m.list.View() + "\n" + m.footer())
	v.AltScreen = true
	return v
}

// footer is the single line under the list: a question, an error or a status.
func (m model) footer() string {
	var text string
	var style lipgloss.Style
	switch {
	case m.pending != nil:
		text, style = fmt.Sprintf("Move %q to Trash? (y/N)", m.pending.Name), confirmStyle
	case m.err != nil:
		text, style = "error: "+m.err.Error(), errStyle
	case m.status != "":
		text, style = m.status, statusStyle
	default:
		return ""
	}
	if w := m.list.Width(); w > 0 {
		text = ansi.Truncate(text, w, "…") // never wrap and push the list up
	}
	return style.Render(text)
}

// displayPath shortens paths inside the home directory to start with "~".
func displayPath(path string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return path
	}
	if path == home {
		return "~"
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return "~" + string(filepath.Separator) + rest
	}
	return path
}

// Run starts the TUI showing the contents of dir.
func Run(dir string) error {
	_, err := tea.NewProgram(newModel(dir)).Run()
	return err
}
