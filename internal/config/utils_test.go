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
