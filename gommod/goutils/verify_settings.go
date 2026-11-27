package goutils

import (
	"strings"
	"time"
)

// VerifySettingsArgs holds each source of verify's tools and timeout, in
// precedence order: flag, then repo config, then default
type VerifySettingsArgs struct {
	FlagTools     []string      // --tools; empty means not given
	FlagTimeout   time.Duration // --tool-timeout; 0 means not given
	ConfigTools   []string      // repo config's tools for the module; nil means no repo config
	ConfigTimeout time.Duration // repo config's timeout; 0 means not set
}

// VerifySettings is the tools and per-tool timeout a verify run uses
type VerifySettings struct {
	Tools   []string
	Timeout time.Duration
}

// ChooseVerifySettings picks verify's tools and per-tool timeout: a flag wins,
// then the repo config, then AllTools() and DefaultCLITimeout
func ChooseVerifySettings(args VerifySettingsArgs) (s VerifySettings) {
	switch {
	case len(args.FlagTools) > 0:
		s.Tools = make([]string, len(args.FlagTools))
		for i, t := range args.FlagTools {
			s.Tools[i] = strings.TrimSpace(t)
		}
	case args.ConfigTools != nil:
		s.Tools = args.ConfigTools
	default:
		s.Tools = AllTools()
	}

	switch {
	case args.FlagTimeout > 0:
		s.Timeout = args.FlagTimeout
	case args.ConfigTimeout > 0:
		s.Timeout = args.ConfigTimeout
	default:
		s.Timeout = DefaultCLITimeout
	}
	return s
}
