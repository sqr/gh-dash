package config

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/utils"
)

func TestUseAdvancedSearch(t *testing.T) {
	tests := []struct {
		name            string
		section         *bool
		defaultAdvanced bool
		want            bool
	}{
		{name: "off when unset everywhere", want: false},
		{name: "inherits the default", defaultAdvanced: true, want: true},
		{name: "section opts in", section: utils.BoolPtr(true), want: true},
		{
			name:            "section opts out",
			section:         utils.BoolPtr(false),
			defaultAdvanced: true,
			want:            false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := Defaults{AdvancedSearch: tt.defaultAdvanced}

			prs := PrsSectionConfig{AdvancedSearch: tt.section}.ToSectionConfig()
			require.Equal(t, tt.want, prs.UseAdvancedSearch(defaults))

			issues := IssuesSectionConfig{AdvancedSearch: tt.section}.ToSectionConfig()
			require.Equal(t, tt.want, issues.UseAdvancedSearch(defaults))
		})
	}
}

func TestUseWatch(t *testing.T) {
	tests := []struct {
		name         string
		section      *bool
		defaultWatch bool
		want         bool
	}{
		{name: "off when unset everywhere", want: false},
		{name: "inherits the default", defaultWatch: true, want: true},
		{name: "section opts in", section: utils.BoolPtr(true), want: true},
		{name: "section opts out", section: utils.BoolPtr(false), defaultWatch: true, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaults := Defaults{Watch: tt.defaultWatch, WatchRequireGreenCi: tt.defaultWatch}
			cfg := PrsSectionConfig{
				Watch:               tt.section,
				WatchRequireGreenCi: tt.section,
			}.ToSectionConfig()
			require.Equal(t, tt.want, cfg.UseWatch(defaults))
			require.Equal(t, tt.want, cfg.UseWatchRequireGreenCi(defaults))
		})
	}
}
