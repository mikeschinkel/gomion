module github.com/mikeschinkel/gomion/gommod/gomcmds/test

go 1.27.0

replace github.com/mikeschinkel/gomion/gommod => ../..

replace github.com/mikeschinkel/go-fsfix => ../../../../go-pkgs/go-fsfix

replace github.com/mikeschinkel/go-diffutils => ../../../../go-pkgs/go-diffutils

replace github.com/mikeschinkel/go-tealeaves/teadiff => ../../../../go-pkgs/go-tealeaves/teadiff

replace github.com/mikeschinkel/go-dt => ../../../../go-pkgs/go-dt

replace github.com/mikeschinkel/go-dt/dtx => ../../../../go-pkgs/go-dt/dtx

replace github.com/mikeschinkel/go-dt/appinfo => ../../../../go-pkgs/go-dt/appinfo

replace github.com/mikeschinkel/go-cliutil => ../../../../go-pkgs/go-cliutil

replace github.com/mikeschinkel/go-cfgstore => ../../../../go-pkgs/go-cfgstore

replace github.com/mikeschinkel/go-logutil => ../../../../go-pkgs/go-logutil

replace github.com/mikeschinkel/go-tealeaves/teagrid => ../../../../go-pkgs/go-tealeaves/teagrid

replace github.com/mikeschinkel/go-tealeaves/teahelp => ../../../../go-pkgs/go-tealeaves/teahelp

replace github.com/mikeschinkel/go-tealeaves/teanotify => ../../../../go-pkgs/go-tealeaves/teanotify

replace github.com/mikeschinkel/go-tealeaves/teacrumbs => ../../../../go-pkgs/go-tealeaves/teacrumbs

replace github.com/mikeschinkel/go-tealeaves/teafields => ../../../../go-pkgs/go-tealeaves/teafields

replace github.com/mikeschinkel/go-tealeaves/teaguide => ../../../../go-pkgs/go-tealeaves/teaguide

replace github.com/mikeschinkel/go-tealeaves/teamodal => ../../../../go-pkgs/go-tealeaves/teamodal

replace github.com/mikeschinkel/go-tealeaves/teastatus => ../../../../go-pkgs/go-tealeaves/teastatus

replace github.com/mikeschinkel/go-tealeaves/teatext => ../../../../go-pkgs/go-tealeaves/teatext

replace github.com/mikeschinkel/go-tealeaves/teatree => ../../../../go-pkgs/go-tealeaves/teatree

replace github.com/mikeschinkel/go-tealeaves/teacolor => ../../../../go-pkgs/go-tealeaves/teacolor

replace github.com/mikeschinkel/go-tealeaves/tealayout => ../../../../go-pkgs/go-tealeaves/tealayout

replace github.com/mikeschinkel/go-tealeaves/teapane => ../../../../go-pkgs/go-tealeaves/teapane

replace github.com/mikeschinkel/go-tealeaves/teautils => ../../../../go-pkgs/go-tealeaves/teautils

replace charm.land/bubbletea/v2 => ../../../../go-3rd-party/bubbletea

replace github.com/charmbracelet/ultraviolet => ../../../../go-3rd-party/ultraviolet

require (
	github.com/mikeschinkel/go-cliutil v0.6.0
	github.com/mikeschinkel/go-dt v0.7.2
	github.com/mikeschinkel/go-fsfix v0.0.0-00010101000000-000000000000
	github.com/mikeschinkel/gomion/gommod v0.0.0-00010101000000-000000000000
)

require (
	charm.land/bubbles/v2 v2.0.0 // indirect
	charm.land/bubbletea/v2 v2.0.2 // indirect
	charm.land/lipgloss/v2 v2.0.0 // indirect
	github.com/alecthomas/chroma/v2 v2.23.1 // indirect
	github.com/atotto/clipboard v0.1.4 // indirect
	github.com/charmbracelet/colorprofile v0.4.3 // indirect
	github.com/charmbracelet/ultraviolet v0.0.0-20260223171050-89c142e4aa73 // indirect
	github.com/charmbracelet/x/ansi v0.11.9 // indirect
	github.com/charmbracelet/x/term v0.2.2 // indirect
	github.com/charmbracelet/x/termios v0.1.1 // indirect
	github.com/charmbracelet/x/windows v0.2.2 // indirect
	github.com/clipperhouse/displaywidth v0.11.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/dlclark/regexp2 v1.11.5 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/jedib0t/go-pretty/v6 v6.7.8 // indirect
	github.com/lucasb-eyer/go-colorful v1.4.1 // indirect
	github.com/mattn/go-runewidth v0.0.30 // indirect
	github.com/mikeschinkel/go-cfgstore v0.4.1 // indirect
	github.com/mikeschinkel/go-diffutils v0.1.0 // indirect
	github.com/mikeschinkel/go-dt/appinfo v0.4.0 // indirect
	github.com/mikeschinkel/go-dt/dtx v0.3.0 // indirect
	github.com/mikeschinkel/go-logutil v0.2.1 // indirect
	github.com/mikeschinkel/go-tealeaves/teacolor v0.1.1 // indirect
	github.com/mikeschinkel/go-tealeaves/teacrumbs v0.2.3 // indirect
	github.com/mikeschinkel/go-tealeaves/teadiff v0.0.0-00010101000000-000000000000 // indirect
	github.com/mikeschinkel/go-tealeaves/teafields v0.2.2 // indirect
	github.com/mikeschinkel/go-tealeaves/teagrid v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teaguide v0.0.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teahelp v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/tealayout v0.2.2 // indirect
	github.com/mikeschinkel/go-tealeaves/teamodal v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teanotify v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teapane v0.0.0-00010101000000-000000000000 // indirect
	github.com/mikeschinkel/go-tealeaves/teastatus v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teatext v0.1.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teatree v0.3.0 // indirect
	github.com/mikeschinkel/go-tealeaves/teautils v0.5.4 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/xo/terminfo v1.0.0 // indirect
	golang.design/x/clipboard v0.7.1 // indirect
	golang.org/x/exp v0.0.0-20260112195511-716be5621a96 // indirect
	golang.org/x/exp/shiny v0.0.0-20260218203240-3dfff04db8fa // indirect
	golang.org/x/image v0.36.0 // indirect
	golang.org/x/mobile v0.0.0-20260204172633-1dceadbbeea3 // indirect
	golang.org/x/mod v0.32.0 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/term v0.48.0 // indirect
	golang.org/x/text v0.34.0 // indirect
	golang.org/x/tools v0.41.0 // indirect
)
