package gomtui

import "charm.land/bubbles/v2/key"

// AppKeyMap defines the key bindings for the application-level (global) keys
type AppKeyMap struct {
	Quit             key.Binding // q - quit at top level
	RefreshData      key.Binding // ctrl+r - refresh caches
	Help             key.Binding // ? - toggle help
	Guide            key.Binding // n - open workflow guide
	Verify           key.Binding // v - run verification
	ViewVerification key.Binding // alt+v - view last verification output
}

// DefaultAppKeyMap returns the default key bindings for the app
func DefaultAppKeyMap() AppKeyMap {
	return AppKeyMap{
		Quit: key.NewBinding(
			key.WithKeys("q", "Q"),
			key.WithHelp("q", "quit (at top level)"),
		),
		RefreshData: key.NewBinding(
			key.WithKeys("ctrl+r"),
			key.WithHelp("ctrl+r", "refresh caches"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "toggle help"),
		),
		Guide: key.NewBinding(
			key.WithKeys("n", "N"),
			key.WithHelp("n", "guide"),
		),
		Verify: key.NewBinding(
			key.WithKeys("v", "V"),
			key.WithHelp("v", "run verification"),
		),
		ViewVerification: key.NewBinding(
			key.WithKeys("alt+v"),
			key.WithHelp("alt+v", "view verification"),
		),
	}
}
