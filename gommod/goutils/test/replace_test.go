package goutils_test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/gomion/gommod/goutils"
)

func TestClassifyReplace(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	tests := []struct {
		name string
		rep  goutils.Replace
		want goutils.ReplaceKind
	}{
		{
			name: "intra-repo relative path",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/foo", ""),
				goutils.NewPathVersion("../internal/foo", ""),
			),
			want: goutils.IntraRepoReplace,
		},
		{
			name: "external relative path",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/bar", ""),
				goutils.NewPathVersion("../../other-repo/bar", ""),
			),
			want: goutils.ExternalReplace,
		},
		{
			name: "external absolute path",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/baz", ""),
				goutils.NewPathVersion("/home/user/repos/other-repo/baz", ""),
			),
			want: goutils.ExternalReplace,
		},
		{
			name: "intra-repo absolute path",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/qux", ""),
				goutils.NewPathVersion("/home/user/repos/myrepo/pkg/qux", ""),
			),
			want: goutils.IntraRepoReplace,
		},
		{
			name: "version-only replace (not local)",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/old", "v1.0.0"),
				goutils.NewPathVersion("example.com/new", "v2.0.0"),
			),
			want: goutils.ExternalReplace,
		},
		{
			name: "empty new path",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/x", ""),
				goutils.NewPathVersion("", ""),
			),
			want: goutils.ExternalReplace,
		},
		{
			name: "dot-slash intra-repo",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/sub", ""),
				goutils.NewPathVersion("./subpkg", ""),
			),
			want: goutils.IntraRepoReplace,
		},
		{
			name: "replace resolves to repo root (child equals parent)",
			rep: goutils.NewReplace(
				goutils.NewPathVersion("example.com/root-dep", ""),
				goutils.NewPathVersion("../", ""),
			),
			want: goutils.IntraRepoReplace,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutils.ClassifyReplace(repoRoot, modDir, tt.rep)
			if got != tt.want {
				t.Errorf("goutils.ClassifyReplace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassifyReplaces(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	replaces := []goutils.Replace{
		goutils.NewReplace(
			goutils.NewPathVersion("example.com/internal", ""),
			goutils.NewPathVersion("../internal", ""),
		),
		goutils.NewReplace(
			goutils.NewPathVersion("example.com/external", ""),
			goutils.NewPathVersion("../../other-repo/external", ""),
		),
		goutils.NewReplace(
			goutils.NewPathVersion("example.com/also-internal", ""),
			goutils.NewPathVersion("./subpkg", ""),
		),
	}

	intraRepo, external := goutils.ClassifyReplaces(repoRoot, modDir, replaces)

	if len(intraRepo) != 2 {
		t.Errorf("expected 2 intra-repo replaces, got %d", len(intraRepo))
	}
	if len(external) != 1 {
		t.Errorf("expected 1 external replace, got %d", len(external))
	}
}

// TestClassifyReplace_LocalPathDetection checks which replacement paths
// ClassifyReplace treats as local filesystem paths. With the repo root at
// "/", every local path resolves inside the repo and classifies as
// intra-repo, so only a non-local (module) path classifies as external.
func TestClassifyReplace_LocalPathDetection(t *testing.T) {
	repoRoot := dt.DirPath("/")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	tests := []struct {
		path  string
		local bool
	}{
		{"./foo", true},
		{"../foo", true},
		{"/abs/path", true},
		{"~/home/path", true},
		{".", true},
		{"..", true},
		{"example.com/mod", false},
		{"github.com/user/repo", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rep := goutils.NewReplace(
				goutils.NewPathVersion("example.com/dep", ""),
				goutils.NewPathVersion(goutils.ModulePath(tt.path), ""),
			)
			want := goutils.ExternalReplace
			if tt.local {
				want = goutils.IntraRepoReplace
			}
			got := goutils.ClassifyReplace(repoRoot, modDir, rep)
			if got != want {
				t.Errorf("ClassifyReplace(%q) = %v, want %v", tt.path, got, want)
			}
		})
	}
}
