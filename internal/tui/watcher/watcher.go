// Package watcher finds PRs that are new to a watched section and builds the
// terminal sequences that report them.
package watcher

import (
	"encoding/base64"
	"fmt"
	"slices"
	"strings"

	"github.com/dlvhdr/gh-dash/v4/internal/data"
)

// Tracker remembers which PRs of one section have already been reported.
type Tracker struct {
	started      bool
	filters      string
	requireGreen bool
	reported     map[string]struct{}
}

// IsReady reports whether a PR should be reported. With requireGreen, it must
// have passing checks, or no checks at all.
func IsReady(pr data.WatchedPullRequest, requireGreen bool) bool {
	if !requireGreen {
		return true
	}
	state := pr.CiState()
	return state == "" || state == "SUCCESS"
}

// Update takes the PRs that match the section's filters now and returns the
// ones to report.
//
// The first check, and the first check after the filters or the CI setting
// change, reports nothing: it records the PRs that are already ready, so
// the backlog isn't announced. A PR that isn't ready yet is reported once it
// is. A PR is reported once while it keeps matching; if it stops matching
// and comes back, it's reported again.
func (t *Tracker) Update(
	filters string,
	requireGreen bool,
	prs []data.WatchedPullRequest,
) []data.WatchedPullRequest {
	baseline := !t.started || filters != t.filters || requireGreen != t.requireGreen
	t.started = true
	t.filters = filters
	t.requireGreen = requireGreen

	matching := make(map[string]struct{}, len(prs))
	for _, pr := range prs {
		matching[pr.Url] = struct{}{}
	}

	if baseline || t.reported == nil {
		t.reported = map[string]struct{}{}
	}
	for url := range t.reported {
		if _, ok := matching[url]; !ok {
			delete(t.reported, url)
		}
	}

	var fresh []data.WatchedPullRequest
	for _, pr := range prs {
		if _, ok := t.reported[pr.Url]; ok || !IsReady(pr, requireGreen) {
			continue
		}
		t.reported[pr.Url] = struct{}{}
		if !baseline {
			fresh = append(fresh, pr)
		}
	}
	return fresh
}

// Describe sums up new PRs for the status message.
func Describe(section string, prs []data.WatchedPullRequest) string {
	if len(prs) == 1 {
		pr := prs[0]
		return fmt.Sprintf(
			"%s#%d %s (%s)",
			pr.Repository.NameWithOwner,
			pr.Number,
			pr.Title,
			section,
		)
	}
	return fmt.Sprintf("%d new PRs in %s", len(prs), section)
}

// Alert is one section's new PRs, waiting for the user to see them.
type Alert struct {
	Section string
	PRs     []data.WatchedPullRequest
}

// Summarize builds the status title and message for the alerts raised since
// the user last pressed a key. The terminal shows one status per program, so
// alerts from several sections are combined.
func Summarize(alerts []Alert) (title, msg string) {
	var sections []string
	for _, a := range alerts {
		if !slices.Contains(sections, a.Section) {
			sections = append(sections, a.Section)
		}
	}

	switch {
	case len(alerts) == 1:
		return "gh-dash: " + alerts[0].Section, Describe(alerts[0].Section, alerts[0].PRs)
	case len(sections) == 1:
		return "gh-dash: " + sections[0], "New PRs in " + sections[0]
	default:
		return "gh-dash", "New PRs in " + strings.Join(sections, ", ")
	}
}

// BlockedStatus is the OSC 7501 sequence that tells Rex the program is
// waiting for the user. Terminals that don't know it ignore it.
func BlockedStatus(title, msg string) string {
	return fmt.Sprintf(
		"\x1b]7501;state=blocked:kind=question:app=gh-dash:title=%s:msg=%s\x1b\\",
		b64(title),
		b64(msg),
	)
}

// ClearedStatus is the OSC 7501 sequence that withdraws the program's status.
func ClearedStatus() string {
	return "\x1b]7501;state=clear:app=gh-dash\x1b\\"
}

func b64(s string) string {
	return base64.StdEncoding.EncodeToString([]byte(s))
}
