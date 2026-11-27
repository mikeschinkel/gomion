package gomcmds_test

import (
	"strings"
	"testing"

	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/gomion"

	_ "github.com/mikeschinkel/gomion/gommod/gomcmds"
)

// TestDefaultRegistryValidates proves no command flag clashes with a global
// flag's name or shortcut, and every definition is valid
func TestDefaultRegistryValidates(t *testing.T) {
	err := cliutil.DefaultRegistry().Validate(gomion.NewOptions())
	if err != nil {
		t.Fatalf("Validate: %v", err)
	}
}

// TestNewOptionsOmitsUnusedGlobals proves --dry-run, --force and --timeout are
// not gomion global flags
func TestNewOptionsOmitsUnusedGlobals(t *testing.T) {
	for _, flag := range []string{"--dry-run", "--force", "--timeout=3", "-f", "-t"} {
		r := run(t, nil, "help", flag)
		wantExit(t, r, cliutil.ExitFlagsParseError)
	}
}

// TestOmittedGlobalsStayReserved proves no command flag takes the name or
// shortcut of a global gomion omits (--force/-f, --timeout/-t, --dry-run), so
// a command that later needs one restores the standard global, letter and all
func TestOmittedGlobalsStayReserved(t *testing.T) {
	err := cliutil.DefaultRegistry().Validate(cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{}))
	if err != nil {
		t.Fatalf("a command flag reuses a reserved global name or shortcut: %v", err)
	}
}

// TestReservedShortcutClashIsCaught proves the check above would fail for a
// command flag that took -f for something other than --force
func TestReservedShortcutClashIsCaught(t *testing.T) {
	registry := cliutil.NewRegistry()
	registry.Register(newClashCmd)
	err := registry.Validate(cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{}))
	if err == nil {
		t.Fatal("Validate accepted a command flag using -f")
	}
	if !strings.Contains(err.Error(), "shortcut") {
		t.Fatalf("Validate failed for another reason: %v", err)
	}
}

type clashCmd struct {
	*cliutil.CmdBase
	fast bool
}

func newClashCmd() cliutil.Command {
	c := &clashCmd{}
	c.CmdBase = cliutil.NewCmdBase(cliutil.CmdArgs{
		Name: "clash",
		FlagSets: []*cliutil.FlagSet{{
			Name:     "clash",
			FlagDefs: []cliutil.FlagDef{{Name: "fast", Shortcut: 'f', Bool: &c.fast}},
		}},
	})
	return c
}

func (c *clashCmd) Handle(cliutil.HandleArgs) error { return nil }
