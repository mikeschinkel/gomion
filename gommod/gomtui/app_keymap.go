package gomtui

import "github.com/charmbracelet/bubbles/key"

// AppKeyMap defines the key bindings for the application-level (global) keys
type AppKeyMap struct {
	Quit             key.Binding // q - quit at top level
	ForceQuit        key.Binding // ctrl+c - emergency quit
	RefreshData      key.Binding // ctrl+r - refresh caches
	Help             key.Binding // ? - toggle help
	Verify           key.Binding // v - run verification
	ViewVerification key.Binding // alt+v - view last verification output
}

// DefaultAppKeyMap returns the default key bindings for the app
func DefaultAppKeyMap() AppKeyMap {
	return AppKeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q"),
			key.WithHelp("q", "quit (at top level)"),
		),
		ForceQuit: key.NewBinding(
			key.WithKeys("ctrl+c"),
			key.WithHelp("ctrl+c", "force quit"),
		),
		RefreshData: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "refresh caches"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Verify: key.NewBinding(
			key.WithKeys("v"),
			key.WithHelp("v", "run verification"),
		),
		ViewVerification: key.NewBinding(
			key.WithKeys("alt+v"),
			key.WithHelp("alt+v", "view verification"),
		),
	}
}
