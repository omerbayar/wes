package tui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
)

// keyMap holds wes's own key bindings. Moving the cursor, paging, searching
// and quitting are handled by the list component (see listKeyMap).
type keyMap struct {
	Open         key.Binding
	Back         key.Binding
	ToggleHidden key.Binding
	Trash        key.Binding
	Confirm      key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Open: key.NewBinding(
			key.WithKeys("enter", "right", "l"),
			key.WithHelp("→", "open"),
		),
		Back: key.NewBinding(
			key.WithKeys("backspace", "left", "h"),
			key.WithHelp("←", "back"),
		),
		ToggleHidden: key.NewBinding(
			key.WithKeys("."),
			key.WithHelp(".", "show hidden"),
		),
		Trash: key.NewBinding(
			key.WithKeys("d", "delete"),
			key.WithHelp("d", "trash"),
		),
		Confirm: key.NewBinding(key.WithKeys("y", "Y")),
	}
}

// shortHelp is what the one-line help at the bottom shows. It must fit in
// 80 columns together with the list's own keys, so "q quit" and "? more"
// stay visible.
func (k keyMap) shortHelp() []key.Binding {
	return []key.Binding{k.Open, k.Back, k.Trash}
}

// fullHelp is what "?" shows.
func (k keyMap) fullHelp() []key.Binding {
	return []key.Binding{k.Open, k.Back, k.Trash, k.ToggleHidden}
}

// listKeyMap is the list's default key map minus the keys wes uses itself:
// left/h and right/l (back/open), d (trash) and esc (would quit by accident).
func listKeyMap() list.KeyMap {
	km := list.DefaultKeyMap()
	km.PrevPage = key.NewBinding(
		key.WithKeys("pgup", "b", "u"),
		key.WithHelp("pgup", "prev page"),
	)
	km.NextPage = key.NewBinding(
		key.WithKeys("pgdown", "f"),
		key.WithHelp("pgdn", "next page"),
	)
	km.Quit = key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	)
	return km
}
