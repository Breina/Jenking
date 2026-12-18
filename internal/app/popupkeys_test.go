package app

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Breina/Jenking/internal/tui/command"
	"github.com/Breina/Jenking/internal/tui/component"
	"github.com/Breina/Jenking/internal/tui/theme"
)

type popupStubView struct {
	popup bool
	typed string
}

func (v *popupStubView) Init() tea.Cmd { return nil }
func (v *popupStubView) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok {
		v.typed += k.String()
	}
	return v, nil
}
func (v *popupStubView) View() string                    { return "" }
func (v *popupStubView) Title() string                   { return "stub" }
func (v *popupStubView) ItemCount() int                  { return 0 }
func (v *popupStubView) Commands() []command.Command     { return nil }
func (v *popupStubView) Shortcuts() []component.Shortcut { return nil }
func (v *popupStubView) SetSize(int, int)                {}
func (v *popupStubView) Close() error                    { return nil }
func (v *popupStubView) HasPopup() bool                  { return v.popup }
func (v *popupStubView) PopupView() string               { return "popup" }
func (v *popupStubView) SearchQuery() string             { return "" }
func (v *popupStubView) ApplySearch(string) tea.Cmd      { return nil }

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

func TestPopupOwnsSlashAndColon(t *testing.T) {
	stub := &popupStubView{popup: true}
	a := App{keys: DefaultKeyMap(), statusBar: component.NewStatusBar(theme.Default()), currentView: stub}
	for _, k := range []string{"a", "/", "b", ":", "S"} {
		m, _ := a.handleKeyMsg(runes(k))
		a = m.(App)
		if mode := a.statusBar.Mode(); mode != component.ModeNormal {
			t.Fatalf("key %q switched the status bar to mode %v while a popup is open", k, mode)
		}
	}
	if stub.typed != "a/b:S" {
		t.Fatalf("popup received %q, want %q", stub.typed, "a/b:S")
	}
}

func TestSlashSearchesWithoutPopup(t *testing.T) {
	stub := &popupStubView{}
	a := App{keys: DefaultKeyMap(), statusBar: component.NewStatusBar(theme.Default()), currentView: stub}
	m, _ := a.handleKeyMsg(runes("/"))
	if got := m.(App); got.statusBar.Mode() != component.ModeSearch {
		t.Fatal("/ did not open search with no popup")
	}
}
