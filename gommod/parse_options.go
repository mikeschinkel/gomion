package gommod

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
	"github.com/mikeschinkel/gomion/gommod/gomion"
)

// ParseOptions converts raw options from clicfg.Options into
// validated gomion.Options with embedded cliutil.GlobalOptions.
// If cliutilOpts is provided, it will be used directly instead of creating a new GlobalOptions.
func ParseOptions(cfgOpts *gomcfg.Options, cliutilOpts *cliutil.GlobalOptions) (opts *gomion.Options, err error) {
	var globalOpts *cliutil.GlobalOptions

	// If cliutilOpts provided, use it directly (preserves all flags like --force, --dry-run)
	globalOpts = cliutilOpts
	if globalOpts == nil {
		// TODO: We need to provide a cliutil.ParseGlobalOptions() that does not require
		//   this validation dance
		var verbosity cliutil.Verbosity
		var v *int
		verbosity, err = cliutil.ParseVerbosity(cfgOpts.Verbosity)
		if err != nil {
			goto end
		}
		v = new(int)
		*v = int(verbosity)
		// Otherwise create new GlobalOptions from config values
		globalOpts = cliutil.NewGlobalOptions(cliutil.GlobalOptionsArgs{
			Quiet:     &cfgOpts.Quiet,
			Verbosity: v,
		})
	}

	opts = gomion.NewOptions(gomion.OptionsArgs{
		GlobalOptions: globalOpts,
	})

end:
	return opts, err
}
