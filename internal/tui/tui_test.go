package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// press feeds a single key press to the model and returns the updated model.
func press(t *testing.T, m model, code rune) model {
	t.Helper()
	next, _ := m.Update(tea.KeyPressMsg{Code: code})
	return next.(model)
}

func TestNavigateIntoAndOut(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"alpha", "beta/inner"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	m := newModel(root)
	m = press(t, m, tea.KeyDown)  // cursor on "beta"
	m = press(t, m, tea.KeyEnter) // open beta

	if want := filepath.Join(root, "beta"); m.path != want {
		t.Fatalf("after enter: path = %q, want %q", m.path, want)
	}
	if len(m.entries) != 1 || m.entries[0].Name != "inner" {
		t.Fatalf("after enter: entries = %+v, want [inner]", m.entries)
	}

	m = press(t, m, tea.KeyBackspace) // back to root

	if m.path != root {
		t.Fatalf("after backspace: path = %q, want %q", m.path, root)
	}
	if got := m.entries[m.cursor].Name; got != "beta" {
		t.Errorf("after backspace: cursor on %q, want %q", got, "beta")
	}
}

func TestEnterOnFileDoesNothing(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	m := press(t, newModel(root), tea.KeyEnter)

	if m.path != root {
		t.Errorf("path = %q, want %q", m.path, root)
	}
}

func TestUnreadableDirKeepsListing(t *testing.T) {
	root := t.TempDir()
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) }) // let TempDir clean up

	m := press(t, newModel(root), tea.KeyEnter)

	if m.path != root {
		t.Errorf("path = %q, want %q (should stay put)", m.path, root)
	}
	if m.err == nil {
		t.Error("err = nil, want permission error")
	}
	if len(m.entries) != 1 {
		t.Errorf("entries = %+v, want listing to be kept", m.entries)
	}
}
