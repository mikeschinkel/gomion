package goutils

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestClassifyReplace(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	tests := []struct {
		name string
		rep  Replace
		want ReplaceKind
	}{
		{
			name: "intra-repo relative path",
			rep: NewReplace(
				NewPathVersion("example.com/foo", ""),
				NewPathVersion("../internal/foo", ""),
			),
			want: IntraRepoReplace,
		},
		{
			name: "external relative path",
			rep: NewReplace(
				NewPathVersion("example.com/bar", ""),
				NewPathVersion("../../other-repo/bar", ""),
			),
			want: ExternalReplace,
		},
		{
			name: "external absolute path",
			rep: NewReplace(
				NewPathVersion("example.com/baz", ""),
				NewPathVersion("/home/user/repos/other-repo/baz", ""),
			),
			want: ExternalReplace,
		},
		{
			name: "intra-repo absolute path",
			rep: NewReplace(
				NewPathVersion("example.com/qux", ""),
				NewPathVersion("/home/user/repos/myrepo/pkg/qux", ""),
			),
			want: IntraRepoReplace,
		},
		{
			name: "version-only replace (not local)",
			rep: NewReplace(
				NewPathVersion("example.com/old", "v1.0.0"),
				NewPathVersion("example.com/new", "v2.0.0"),
			),
			want: ExternalReplace,
		},
		{
			name: "empty new path",
			rep: NewReplace(
				NewPathVersion("example.com/x", ""),
				NewPathVersion("", ""),
			),
			want: ExternalReplace,
		},
		{
			name: "dot-slash intra-repo",
			rep: NewReplace(
				NewPathVersion("example.com/sub", ""),
				NewPathVersion("./subpkg", ""),
			),
			want: IntraRepoReplace,
		},
		{
			name: "replace resolves to repo root (child equals parent)",
			rep: NewReplace(
				NewPathVersion("example.com/root-dep", ""),
				NewPathVersion("../", ""),
			),
			want: IntraRepoReplace,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyReplace(repoRoot, modDir, tt.rep)
			if got != tt.want {
				t.Errorf("ClassifyReplace() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestClassifyReplaces(t *testing.T) {
	repoRoot := dt.DirPath("/home/user/repos/myrepo")
	modDir := dt.DirPath("/home/user/repos/myrepo/gommod")

	replaces := []Replace{
		NewReplace(
			NewPathVersion("example.com/internal", ""),
			NewPathVersion("../internal", ""),
		),
		NewReplace(
			NewPathVersion("example.com/external", ""),
			NewPathVersion("../../other-repo/external", ""),
		),
		NewReplace(
			NewPathVersion("example.com/also-internal", ""),
			NewPathVersion("./subpkg", ""),
		),
	}

	intraRepo, external := ClassifyReplaces(repoRoot, modDir, replaces)

	if len(intraRepo) != 2 {
		t.Errorf("expected 2 intra-repo replaces, got %d", len(intraRepo))
	}
	if len(external) != 1 {
		t.Errorf("expected 1 external replace, got %d", len(external))
	}
}

func TestIsLocalPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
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
			got := isLocalPath(tt.path)
			if got != tt.want {
				t.Errorf("isLocalPath(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}
