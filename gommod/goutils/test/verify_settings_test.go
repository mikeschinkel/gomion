package goutils_test

import (
	"slices"
	"testing"
	"time"

	"github.com/mikeschinkel/gomion/gommod/goutils"
)

func TestChooseVerifySettings(t *testing.T) {
	tests := []struct {
		name        string
		args        goutils.VerifySettingsArgs
		wantTools   []string
		wantTimeout time.Duration
	}{
		{
			name:        "nothing set uses every tool and the CLI default timeout",
			args:        goutils.VerifySettingsArgs{},
			wantTools:   goutils.AllTools(),
			wantTimeout: goutils.DefaultCLITimeout,
		},
		{
			name: "repo config beats the defaults",
			args: goutils.VerifySettingsArgs{
				ConfigTools:   []string{"vet", "lint"},
				ConfigTimeout: 3 * time.Minute,
			},
			wantTools:   []string{"vet", "lint"},
			wantTimeout: 3 * time.Minute,
		},
		{
			name: "flags beat repo config",
			args: goutils.VerifySettingsArgs{
				FlagTools:     []string{"test"},
				FlagTimeout:   7 * time.Minute,
				ConfigTools:   []string{"vet", "lint"},
				ConfigTimeout: 3 * time.Minute,
			},
			wantTools:   []string{"test"},
			wantTimeout: 7 * time.Minute,
		},
		{
			name: "flag tools are trimmed",
			args: goutils.VerifySettingsArgs{
				FlagTools: []string{" vet", "test "},
			},
			wantTools:   []string{"vet", "test"},
			wantTimeout: goutils.DefaultCLITimeout,
		},
		{
			name: "a flag tool list with config timeout takes each from its own source",
			args: goutils.VerifySettingsArgs{
				FlagTools:     []string{"vet"},
				ConfigTools:   []string{"lint"},
				ConfigTimeout: 2 * time.Minute,
			},
			wantTools:   []string{"vet"},
			wantTimeout: 2 * time.Minute,
		},
		{
			name: "a flag timeout with config tools takes each from its own source",
			args: goutils.VerifySettingsArgs{
				FlagTimeout: 9 * time.Minute,
				ConfigTools: []string{"lint"},
			},
			wantTools:   []string{"lint"},
			wantTimeout: 9 * time.Minute,
		},
		{
			name: "an empty repo config tool list is kept, not replaced by the default",
			args: goutils.VerifySettingsArgs{
				ConfigTools: []string{},
			},
			wantTools:   []string{},
			wantTimeout: goutils.DefaultCLITimeout,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutils.ChooseVerifySettings(tt.args)
			if !slices.Equal(got.Tools, tt.wantTools) {
				t.Errorf("Tools = %q, want %q", got.Tools, tt.wantTools)
			}
			if got.Timeout != tt.wantTimeout {
				t.Errorf("Timeout = %v, want %v", got.Timeout, tt.wantTimeout)
			}
		})
	}
}
