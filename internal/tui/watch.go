package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	log "charm.land/log/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/watcher"
)

const (
	defaultWatchIntervalSeconds = 60
	minWatchIntervalSeconds     = 10
)

// watchState is the PR watcher's state: one tracker per watched section, and
// the alerts the terminal is showing as the "blocked" status.
type watchState struct {
	sections map[section.Section]*sectionWatch
	alerts   []watcher.Alert
}

type sectionWatch struct {
	tracker  watcher.Tracker
	inFlight bool
}

type watchTickMsg struct{}

type watchResultMsg struct {
	section      section.Section
	filters      string
	requireGreen bool
	prs          []data.WatchedPullRequest
	err          error
}

func (m *Model) watchInterval() time.Duration {
	secs := m.ctx.Config.Defaults.WatchIntervalSeconds
	if secs == 0 {
		secs = defaultWatchIntervalSeconds
	}
	secs = max(secs, minWatchIntervalSeconds)
	return time.Duration(secs) * time.Second
}

func (m *Model) scheduleWatchCheck() tea.Cmd {
	return tea.Tick(m.watchInterval(), func(time.Time) tea.Msg {
		return watchTickMsg{}
	})
}

// checkWatchedSections searches every PR section that has watch on, in the
// background. It reads each section's current query, so a search typed in
// the section's search bar is watched too. The tables aren't touched.
func (m *Model) checkWatchedSections() tea.Cmd {
	if m.watch.sections == nil {
		m.watch.sections = map[section.Section]*sectionWatch{}
	}
	defaults := m.ctx.Config.Defaults

	watched := map[section.Section]struct{}{}
	var cmds []tea.Cmd
	for _, s := range m.prs {
		cfg := s.GetConfig()
		if !cfg.UseWatch(defaults) {
			continue
		}
		watched[s] = struct{}{}

		w := m.watch.sections[s]
		if w == nil {
			w = &sectionWatch{}
			m.watch.sections[s] = w
		}
		if w.inFlight {
			continue
		}
		w.inFlight = true

		s := s
		filters := s.GetFilters()
		advancedSearch := cfg.UseAdvancedSearch(defaults)
		requireGreen := cfg.UseWatchRequireGreenCi(defaults)
		cmds = append(cmds, func() tea.Msg {
			prs, err := data.FetchWatchedPullRequests(filters, advancedSearch)
			return watchResultMsg{
				section:      s,
				filters:      filters,
				requireGreen: requireGreen,
				prs:          prs,
				err:          err,
			}
		})
	}

	// Forget sections that were removed or no longer have watch on.
	for s := range m.watch.sections {
		if _, ok := watched[s]; !ok {
			delete(m.watch.sections, s)
		}
	}

	return tea.Batch(cmds...)
}

// onWatchResult reports the PRs that are new to the section, if any.
func (m *Model) onWatchResult(msg watchResultMsg) tea.Cmd {
	w := m.watch.sections[msg.section]
	if w == nil {
		return nil
	}
	w.inFlight = false
	if msg.err != nil {
		log.Error("Watching PRs failed", "filters", msg.filters, "err", msg.err)
		return nil
	}

	fresh := w.tracker.Update(msg.filters, msg.requireGreen, msg.prs)
	if len(fresh) == 0 {
		return nil
	}

	sectionTitle := msg.section.GetConfig().Title
	log.Info("New PRs in watched section", "section", sectionTitle, "count", len(fresh))
	m.watch.alerts = append(m.watch.alerts, watcher.Alert{Section: sectionTitle, PRs: fresh})
	title, description := watcher.Summarize(m.watch.alerts)

	// Clear first so Rex raises the indicator again even if it was dismissed.
	return tea.Sequence(
		tea.Raw(watcher.ClearedStatus()),
		tea.Raw(watcher.BlockedStatus(title, description)),
	)
}

func (m *Model) isWatchAlerting() bool {
	return len(m.watch.alerts) > 0
}

// clearWatchAlert withdraws the "blocked" status, if it's showing.
func (m *Model) clearWatchAlert() tea.Cmd {
	if !m.isWatchAlerting() {
		return nil
	}
	m.watch.alerts = nil
	return tea.Raw(watcher.ClearedStatus())
}
