package tui

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/omerbayar/wes/internal/core"
)

// press feeds a key press to the model, runs the command it returns (if
// any) the way Bubble Tea would, and returns the updated model.
func press(t *testing.T, m model, k tea.KeyPressMsg) model {
	t.Helper()
	next, cmd := m.Update(k)
	m = next.(model)
	if cmd != nil {
		if msg, ok := cmd().(trashDoneMsg); ok {
			next, _ = m.Update(msg)
			m = next.(model)
		}
	}
	return m
}

// Keys used in the tests.
var (
	keyDown      = tea.KeyPressMsg{Code: tea.KeyDown}
	keyEnter     = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyBackspace = tea.KeyPressMsg{Code: tea.KeyBackspace}
)

// keyRune builds the key press for a printable character such as 'd'.
func keyRune(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Text: string(r)}
}

// visibleNames lists the names currently shown in the list.
func visibleNames(m model) []string {
	var out []string
	for _, li := range m.list.Items() {
		out = append(out, li.(item).Name)
	}
	return out
}

// mkdirs creates the given directories under root.
func mkdirs(t *testing.T, root string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

// touch creates empty files under root.
func touch(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(root, f), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNavigateIntoAndOut(t *testing.T) {
	root := t.TempDir()
	mkdirs(t, root, "alpha", "beta/inner")

	m := newModel(root)
	m = press(t, m, keyDown)  // cursor on "beta"
	m = press(t, m, keyEnter) // open beta

	if want := filepath.Join(root, "beta"); m.path != want {
		t.Fatalf("after enter: path = %q, want %q", m.path, want)
	}
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{"inner"}) {
		t.Fatalf("after enter: entries = %v, want [inner]", got)
	}

	m = press(t, m, keyBackspace) // back to root

	if m.path != root {
		t.Fatalf("after backspace: path = %q, want %q", m.path, root)
	}
	if e, _ := m.selected(); e.Name != "beta" {
		t.Errorf("after backspace: cursor on %q, want %q", e.Name, "beta")
	}
}

func TestEnterOnFileDoesNothing(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.txt")

	m := press(t, newModel(root), keyEnter)

	if m.path != root {
		t.Errorf("path = %q, want %q", m.path, root)
	}
}

func TestUnreadableDirKeepsListing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any directory, so there is no permission error to test")
	}
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) }) // let TempDir clean up

	m := press(t, newModel(root), keyEnter)

	if m.path != root {
		t.Errorf("path = %q, want %q (should stay put)", m.path, root)
	}
	if m.err == nil {
		t.Error("err = nil, want permission error")
	}
	if got := visibleNames(m); len(got) != 1 {
		t.Errorf("entries = %v, want listing to be kept", got)
	}
}

func TestToggleHidden(t *testing.T) {
	root := t.TempDir()
	touch(t, root, ".secret", "visible")

	m := newModel(root)
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{"visible"}) {
		t.Fatalf("initially: %v, want [visible]", got)
	}

	m = press(t, m, keyRune('.'))
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{".secret", "visible"}) {
		t.Fatalf("after '.': %v, want [.secret visible]", got)
	}

	m = press(t, m, keyRune('.'))
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{"visible"}) {
		t.Errorf("after second '.': %v, want [visible]", got)
	}
}

// fakeTrash records the paths it is asked to trash and moves them into its
// own temporary directory, standing in for the system Trash.
type fakeTrash struct {
	dir   string
	calls []string
	err   error
}

func (f *fakeTrash) trash(path string) error {
	f.calls = append(f.calls, path)
	if f.err != nil {
		return f.err
	}
	return os.Rename(path, filepath.Join(f.dir, filepath.Base(path)))
}

func TestTrashAsksBeforeMoving(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.txt", "b.txt")
	ft := &fakeTrash{dir: t.TempDir()}

	m := newModel(root)
	m.trash = ft.trash

	// d then n: asks, then cancels without touching anything.
	m = press(t, m, keyRune('d'))
	if m.pending == nil || m.pending.Name != "a.txt" {
		t.Fatalf("after 'd': pending = %+v, want a.txt", m.pending)
	}
	m = press(t, m, keyRune('n'))
	if m.pending != nil || len(ft.calls) != 0 {
		t.Fatalf("after 'n': pending = %+v, calls = %v; want nothing trashed", m.pending, ft.calls)
	}

	// d then y: moves a.txt, list refreshes, cursor stays in place.
	m = press(t, m, keyRune('d'))
	m = press(t, m, keyRune('y'))

	if want := []string{filepath.Join(root, "a.txt")}; !reflect.DeepEqual(ft.calls, want) {
		t.Fatalf("trash calls = %v, want %v", ft.calls, want)
	}
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{"b.txt"}) {
		t.Errorf("after trash: entries = %v, want [b.txt]", got)
	}
	if m.status == "" {
		t.Error("status is empty, want a confirmation message")
	}
}

func TestTrashErrorIsShown(t *testing.T) {
	root := t.TempDir()
	touch(t, root, "a.txt")
	ft := &fakeTrash{dir: t.TempDir(), err: errors.New("disk on fire")}

	m := newModel(root)
	m.trash = ft.trash
	m = press(t, m, keyRune('d'))
	m = press(t, m, keyRune('y'))

	if m.err == nil {
		t.Error("err = nil, want the trash error")
	}
	if got := visibleNames(m); !reflect.DeepEqual(got, []string{"a.txt"}) {
		t.Errorf("entries = %v, want a.txt still listed", got)
	}
}

func TestFormatSize(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{1023, "1023 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{5 * 1024 * 1024, "5.0 MB"},
		{3 * 1024 * 1024 * 1024, "3.0 GB"},
		{2 << 40, "2.0 TB"},
	}
	for _, tt := range tests {
		if got := formatSize(tt.n); got != tt.want {
			t.Errorf("formatSize(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestRenderRowWidth(t *testing.T) {
	e := core.Entry{
		Name:    "a-very-long-file-name-that-will-not-fit-in-a-narrow-terminal.txt",
		Size:    123456,
		ModTime: time.Date(2025, 1, 2, 3, 4, 0, 0, time.Local),
	}
	for _, width := range []int{80, 60} {
		for _, selected := range []bool{false, true} {
			row := renderRow(e, selected, width)
			if got := ansi.StringWidth(row); got != width {
				t.Errorf("width %d, selected %v: row is %d cells: %q", width, selected, got, row)
			}
		}
	}
	// Narrow terminals drop the columns but must not overflow.
	if got := ansi.StringWidth(renderRow(e, false, 20)); got > 20 {
		t.Errorf("width 20: row is %d cells, want <= 20", got)
	}
}
