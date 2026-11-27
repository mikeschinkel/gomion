package gomion

import (
	"github.com/mikeschinkel/go-cliutil"
)

var _ cliutil.Options = (*Options)(nil)

// Options holds the run's global flags. It embeds *cliutil.GlobalOptions for
// --quiet and --verbosity.
type Options struct {
	*cliutil.GlobalOptions
}

// NewOptions is gomion's cliutil.OptionsFunc. It omits --dry-run, --force and
// --timeout, which no gomion command reads.
func NewOptions() cliutil.Options {
	return &Options{
		GlobalOptions: cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{
			Omit: []string{
				cliutil.DryRunFlagName,
				cliutil.ForceFlagName,
				cliutil.TimeoutFlagName,
			},
		}),
	}
}
