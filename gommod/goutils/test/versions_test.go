package goutils_test

import (
	"testing"

	"github.com/mikeschinkel/gomion/gommod/goutils"
)

func TestUnifyFindings(t *testing.T) {
	tests := []struct {
		name     string
		findings []goutils.FindingType
		want     goutils.FindingType
	}{
		{
			name:     "no findings returns NoChanges",
			findings: nil,
			want:     goutils.FindingNoChanges,
		},
		{
			name:     "single Breaking returns Breaking",
			findings: []goutils.FindingType{goutils.FindingBreaking},
			want:     goutils.FindingBreaking,
		},
		{
			name:     "single Unknown returns Unknown",
			findings: []goutils.FindingType{goutils.FindingUnknown},
			want:     goutils.FindingUnknown,
		},
		{
			name:     "single LikelyCompatible returns LikelyCompatible",
			findings: []goutils.FindingType{goutils.FindingLikelyCompatible},
			want:     goutils.FindingLikelyCompatible,
		},
		{
			name:     "single MaybeCompatible returns MaybeCompatible",
			findings: []goutils.FindingType{goutils.FindingMaybeCompatible},
			want:     goutils.FindingMaybeCompatible,
		},
		{
			name:     "single NoChanges returns NoChanges",
			findings: []goutils.FindingType{goutils.FindingNoChanges},
			want:     goutils.FindingNoChanges,
		},
		{
			name:     "single Unspecified returns NoChanges",
			findings: []goutils.FindingType{goutils.FindingUnspecified},
			want:     goutils.FindingNoChanges,
		},
		// Breaking wins over everything
		{
			name: "Breaking wins over Unknown",
			findings: []goutils.FindingType{
				goutils.FindingUnknown,
				goutils.FindingBreaking,
			},
			want: goutils.FindingBreaking,
		},
		{
			name: "Breaking wins over LikelyCompatible",
			findings: []goutils.FindingType{
				goutils.FindingLikelyCompatible,
				goutils.FindingBreaking,
			},
			want: goutils.FindingBreaking,
		},
		{
			name: "Breaking first short-circuits",
			findings: []goutils.FindingType{
				goutils.FindingBreaking,
				goutils.FindingLikelyCompatible,
				goutils.FindingUnknown,
			},
			want: goutils.FindingBreaking,
		},
		// Unknown wins over MaybeCompatible and LikelyCompatible
		{
			name: "Unknown wins over LikelyCompatible",
			findings: []goutils.FindingType{
				goutils.FindingLikelyCompatible,
				goutils.FindingUnknown,
			},
			want: goutils.FindingUnknown,
		},
		{
			name: "Unknown wins over MaybeCompatible",
			findings: []goutils.FindingType{
				goutils.FindingMaybeCompatible,
				goutils.FindingUnknown,
			},
			want: goutils.FindingUnknown,
		},
		// MaybeCompatible wins over LikelyCompatible
		{
			name: "MaybeCompatible wins over LikelyCompatible",
			findings: []goutils.FindingType{
				goutils.FindingLikelyCompatible,
				goutils.FindingMaybeCompatible,
			},
			want: goutils.FindingMaybeCompatible,
		},
		{
			name: "MaybeCompatible wins over LikelyCompatible reversed",
			findings: []goutils.FindingType{
				goutils.FindingMaybeCompatible,
				goutils.FindingLikelyCompatible,
			},
			want: goutils.FindingMaybeCompatible,
		},
		// LikelyCompatible wins over NoChanges
		{
			name: "LikelyCompatible wins over NoChanges",
			findings: []goutils.FindingType{
				goutils.FindingNoChanges,
				goutils.FindingLikelyCompatible,
			},
			want: goutils.FindingLikelyCompatible,
		},
		// NoChanges and Unspecified are neutral
		{
			name: "NoChanges and Unspecified produce NoChanges",
			findings: []goutils.FindingType{
				goutils.FindingNoChanges,
				goutils.FindingUnspecified,
			},
			want: goutils.FindingNoChanges,
		},
		// LikelyCompatible does not override MaybeCompatible
		{
			name: "LikelyCompatible does not override MaybeCompatible",
			findings: []goutils.FindingType{
				goutils.FindingMaybeCompatible,
				goutils.FindingLikelyCompatible,
				goutils.FindingNoChanges,
			},
			want: goutils.FindingMaybeCompatible,
		},
		// UserReviewedNonBreaking
		{
			name:     "single UserReviewedNonBreaking returns itself",
			findings: []goutils.FindingType{goutils.FindingUserReviewedNonBreaking},
			want:     goutils.FindingUserReviewedNonBreaking,
		},
		{
			name: "UserReviewedNonBreaking wins over NoChanges",
			findings: []goutils.FindingType{
				goutils.FindingNoChanges,
				goutils.FindingUserReviewedNonBreaking,
			},
			want: goutils.FindingUserReviewedNonBreaking,
		},
		{
			name: "MaybeCompatible wins over UserReviewedNonBreaking",
			findings: []goutils.FindingType{
				goutils.FindingUserReviewedNonBreaking,
				goutils.FindingMaybeCompatible,
			},
			want: goutils.FindingMaybeCompatible,
		},
		{
			name: "Breaking wins over UserReviewedNonBreaking",
			findings: []goutils.FindingType{
				goutils.FindingUserReviewedNonBreaking,
				goutils.FindingBreaking,
			},
			want: goutils.FindingBreaking,
		},
		// Full priority chain
		{
			name: "full priority chain without Breaking",
			findings: []goutils.FindingType{
				goutils.FindingNoChanges,
				goutils.FindingLikelyCompatible,
				goutils.FindingMaybeCompatible,
				goutils.FindingUnknown,
			},
			want: goutils.FindingUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goutils.UnifyFindings(tt.findings...)
			if got != tt.want {
				t.Errorf("UnifyFindings(%v) = %q, want %q", tt.findings, got, tt.want)
			}
		})
	}
}

func TestSuggestNextVersions(t *testing.T) {
	tests := []struct {
		name       string
		latestTag  string
		breaking   bool
		wantCompat string
		wantBreak  string
		wantErr    bool
	}{
		{
			name:       "patch bump for compatible v1.x",
			latestTag:  "v1.2.3",
			breaking:   false,
			wantCompat: "v1.2.4",
			wantBreak:  "v2.0.0",
		},
		{
			name:       "major bump for breaking v1.x",
			latestTag:  "v1.2.3",
			breaking:   true,
			wantCompat: "",
			wantBreak:  "v2.0.0",
		},
		{
			name:       "patch bump for compatible v0.x",
			latestTag:  "v0.5.0",
			breaking:   false,
			wantCompat: "v0.5.1",
			wantBreak:  "v0.6.0",
		},
		{
			name:       "minor bump for breaking v0.x",
			latestTag:  "v0.5.0",
			breaking:   true,
			wantCompat: "",
			wantBreak:  "v0.6.0",
		},
		{
			name:       "v0.0.x compatible bump",
			latestTag:  "v0.0.1",
			breaking:   false,
			wantCompat: "v0.0.2",
			wantBreak:  "v0.1.0",
		},
		{
			name:      "invalid tag returns error",
			latestTag: "not-semver",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := goutils.SuggestNextVersions(tt.latestTag, tt.breaking)
			if tt.wantErr {
				if err == nil {
					t.Errorf("SuggestNextVersions(%q, %v) expected error, got nil", tt.latestTag, tt.breaking)
				}
				return
			}
			if err != nil {
				t.Errorf("SuggestNextVersions(%q, %v) unexpected error: %v", tt.latestTag, tt.breaking, err)
				return
			}
			if got.Compatible != tt.wantCompat {
				t.Errorf("SuggestNextVersions(%q, %v).Compatible = %q, want %q",
					tt.latestTag, tt.breaking, got.Compatible, tt.wantCompat)
			}
			if got.Breaking != tt.wantBreak {
				t.Errorf("SuggestNextVersions(%q, %v).Breaking = %q, want %q",
					tt.latestTag, tt.breaking, got.Breaking, tt.wantBreak)
			}
		})
	}
}
