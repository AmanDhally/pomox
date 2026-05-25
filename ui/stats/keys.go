package stats

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Quit   key.Binding
	Range1 key.Binding
	Range2 key.Binding
	Range3 key.Binding
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{
		k.Range1, k.Range2, k.Range3, k.Quit,
	}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{}
}

var Keys = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("ctrl+c", "q"),
		key.WithHelp("q", "quit"),
	),
	Range1: key.NewBinding(
		key.WithKeys("1"),
		key.WithHelp("1", "7 days"),
	),
	Range2: key.NewBinding(
		key.WithKeys("2"),
		key.WithHelp("2", "30 days"),
	),
	Range3: key.NewBinding(
		key.WithKeys("3"),
		key.WithHelp("3", "1 year"),
	),
}
