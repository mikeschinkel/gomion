package gomcfg

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"

	"github.com/mikeschinkel/go-cfgstore"
	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/appinfo"
)

const (
	RootConfigV1Version = 1
	RootConfigV1Schema  = "https://gomion.github.io/schemas/v1/root-schema.json"

	// ConfigSlug provides the directory under ~/.config/ where configuration will be stored
	ConfigSlug dt.PathSegment = "gomion"

	// ConfigFile is the path for where the config file will be stored in the config directory
	ConfigFile dt.RelFilepath = "config.json"
)

var _ Config = (*RootConfigV1)(nil)
var _ cfgstore.RootConfig = (*RootConfigV1)(nil)

// RootConfigV1 represents the root configuration structure as defined in ADR-001
type RootConfigV1 struct {
	rootConfigV1Base `json:",inline"`
}

// Merge layers c, the project config, over rc, the config merged so far (the
// user's CLI config). go-cfgstore calls it on the later, higher-precedence
// config. A project value replaces the CLI value only when it is set, because
// the project file, <repo>/.gomion/config.json, is the repo config and rarely
// holds root keys.
func (c *RootConfigV1) Merge(rc cfgstore.RootConfig) cfgstore.RootConfig {
	var merged RootConfigV1
	var base, ok = rc.(*RootConfigV1)

	if !ok || base == nil {
		merged = *c
		goto end
	}
	merged = *base
	if len(c.ScanDirs) > 0 {
		merged.ScanDirs = c.ScanDirs
	}
	if len(c.ModuleSpecs) > 0 {
		merged.ModuleSpecs = c.ModuleSpecs
	}
end:
	return &merged
}

func (c *RootConfigV1) RootConfig() {}

// Base struct with non-polymorphic fields
type rootConfigV1Base struct {
	Schema      string   `json:"$schema"`
	Version     int      `json:"version"`
	ScanDirs    []string `json:"scan_dirs,omitempty"`
	ModuleSpecs []string `json:"module_specs,omitempty"`
}

//goland:noinspection GoUnusedExportedFunction
func NewRootConfigV1() (c *RootConfigV1) {
	return &RootConfigV1{
		rootConfigV1Base: rootConfigV1Base{
			Schema:  RootConfigV1Schema,
			Version: RootConfigV1Version,
		},
	}
}

func (c *RootConfigV1) Config() {}

func (c *RootConfigV1) Normalize(cfgstore.NormalizeArgs) (err error) {
	c.Schema = RootConfigV1Schema
	c.Version = RootConfigV1Version
	return err
}

func (c *RootConfigV1) String() string {
	return string(c.Bytes())
}

func (c *RootConfigV1) Bytes() []byte {
	b, err := jsonv2.Marshal(c, jsontext.WithIndent("  "))
	if err != nil {
		panic(err)
	}
	return b
}

type SaveRootConfigV1Args struct {
	AppInfo appinfo.AppInfo
}

func SaveRootConfigV1(config *RootConfigV1, args SaveRootConfigV1Args) (err error) {
	var store cfgstore.ConfigStore

	store = cfgstore.NewConfigStore(cfgstore.CLIConfigDirType, cfgstore.ConfigStoreArgs{
		ConfigSlug:  ConfigSlug,
		RelFilepath: ConfigFile,
	})

	err = store.SaveJSON(config)
	if err != nil {
		goto end
	}

end:
	return err
}
