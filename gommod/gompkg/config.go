package gompkg

import (
	"github.com/mikeschinkel/go-cliutil"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/gomcfg"
)

var _ cliutil.Config = (*Config)(nil)

// Config is the user's root config, parsed into typed values
type Config struct {
	ScanDirs    []dt.DirPath
	ModuleSpecs []ModuleSpec
}

func (c *Config) Config() {}

// ParseConfig parses the *gomcfg.RootConfigV1 a run loaded into a *Config. A
// command that needs parsed config calls it from ApplyConfig, so go-cliutil
// maps a failure to ExitConfigParseError.
func ParseConfig(cfg cliutil.Config) (c *Config, err error) {
	var root *gomcfg.RootConfigV1
	var scanDirs []dt.DirPath
	var modSpecs []ModuleSpec

	root = cliutil.ConfigAs[*gomcfg.RootConfigV1](cfg)

	scanDirs, err = dt.ParseDirPaths(root.ScanDirs)
	if err != nil {
		goto end
	}

	modSpecs, err = ParseModuleSpecs(root.ModuleSpecs)
	if err != nil {
		goto end
	}

	c = &Config{
		ScanDirs:    scanDirs,
		ModuleSpecs: modSpecs,
	}
end:
	return c, err
}
