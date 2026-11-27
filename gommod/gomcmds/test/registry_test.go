package gomcmds_test

import (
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
