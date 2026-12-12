package config

import (
	"fmt"
	"os"
	"strings"
)

func (cfg Config) GetFullScreenDiffPagerEnv() []string {
	diff := cfg.Pager.Diff
	if diff == "" {
		diff = "less"
	}
	if diff == "delta" {
		diff = "delta --paging always"
	}

	env := os.Environ()
	env = append(
		env,
		"LESS=CRX",
		fmt.Sprintf(
			"GH_PAGER=%s",
			diff,
		),
	)

	return env
}

func (cfg PrsSectionConfig) ToSectionConfig() SectionConfig {
	return SectionConfig{
		Title:          cfg.Title,
		Filters:        cfg.Filters,
		Limit:          cfg.Limit,
		Type:           cfg.Type,
		AdvancedSearch: cfg.AdvancedSearch,

		Watch:               cfg.Watch,
		WatchRequireGreenCi: cfg.WatchRequireGreenCi,
		HideApproved:        cfg.HideApproved,
	}
}

func (cfg IssuesSectionConfig) ToSectionConfig() SectionConfig {
	return SectionConfig{
		Title:          cfg.Title,
		Filters:        cfg.Filters,
		Limit:          cfg.Limit,
		AdvancedSearch: cfg.AdvancedSearch,
	}
}

func (cfg NotificationsSectionConfig) ToSectionConfig() SectionConfig {
	return SectionConfig{
		Title:   cfg.Title,
		Filters: cfg.Filters,
		Limit:   cfg.Limit,
	}
}

// UseAdvancedSearch reports whether the section should be searched with
// GitHub's advanced search. A section's own setting wins over the default.
func (cfg SectionConfig) UseAdvancedSearch(defaults Defaults) bool {
	if cfg.AdvancedSearch != nil {
		return *cfg.AdvancedSearch
	}
	return defaults.AdvancedSearch
}

// UseWatch reports whether the section should be watched for new PRs. A
// section's own setting wins over the default.
func (cfg SectionConfig) UseWatch(defaults Defaults) bool {
	if cfg.Watch != nil {
		return *cfg.Watch
	}
	return defaults.Watch
}

// UseWatchRequireGreenCi reports whether a watched section should wait for a
// new PR's checks to pass before reporting it. A section's own setting wins
// over the default.
func (cfg SectionConfig) UseWatchRequireGreenCi(defaults Defaults) bool {
	if cfg.WatchRequireGreenCi != nil {
		return *cfg.WatchRequireGreenCi
	}
	return defaults.WatchRequireGreenCi
}

func MergeColumnConfigs(defaultCfg, sectionCfg ColumnConfig) ColumnConfig {
	colCfg := defaultCfg
	if sectionCfg.Width != nil {
		colCfg.Width = sectionCfg.Width
	}
	if sectionCfg.Hidden != nil {
		colCfg.Hidden = sectionCfg.Hidden
	}
	return colCfg
}

func TruncateCommand(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", "")
	if len(cmd) > 30 {
		return cmd[:30] + "..."
	}
	return cmd
}

// UseHideApproved reports whether the section leaves out the PRs the user
// has approved. A value set on the section overrides the default.
func (cfg SectionConfig) UseHideApproved(defaults Defaults) bool {
	if cfg.HideApproved != nil {
		return *cfg.HideApproved
	}
	return defaults.HideApproved
}
