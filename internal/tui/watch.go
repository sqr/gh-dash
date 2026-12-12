package tui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	log "charm.land/log/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/watcher"
)

const (
	defaultWatchIntervalSeconds = 60
	minWatchIntervalSeconds     = 10
)

// watchState is the PR watcher's state: one tracker per watched section, the
// alerts the terminal is showing as the "blocked" status, and how many new
// PRs each section's tab points out until the user opens it.
type watchState struct {
	sections map[section.Section]*sectionWatch
	alerts   []watcher.Alert
	unseen   map[section.Section]int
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
// the section's search bar is watched too. Only a check that finds new PRs
// reloads the section's table (see onWatchResult).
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
		hideApproved := cfg.UseHideApproved(defaults)
		cmds = append(cmds, func() tea.Msg {
			prs, err := data.FetchWatchedPullRequests(filters, advancedSearch)
			if hideApproved {
				prs = withoutApproved(prs)
			}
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
	for s := range m.watch.unseen {
		if _, ok := watched[s]; !ok {
			delete(m.watch.unseen, s)
			m.syncTabBadges()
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

	if m.watch.unseen == nil {
		m.watch.unseen = map[section.Section]int{}
	}
	m.watch.unseen[msg.section] += len(fresh)
	m.syncTabBadges()

	// Clear first so Rex raises the indicator again even if it was dismissed.
	return tea.Batch(
		tea.Sequence(
			tea.Raw(watcher.ClearedStatus()),
			tea.Raw(watcher.BlockedStatus(title, description)),
		),
		m.refreshWatchedSection(msg.section),
	)
}

// refreshWatchedSection reloads a section the watcher found new PRs in, so
// they're listed by the time the user looks. The current rows stay on
// screen while it loads, and the selection stays on the same PR.
func (m *Model) refreshWatchedSection(s section.Section) tea.Cmd {
	keeper, ok := s.(section.RowKeeper)
	if !ok {
		return nil
	}
	keeper.ResetForRefresh(true)
	cmds := s.FetchNextPageSectionRows()
	cmds = append(cmds, m.tabs.SetAllLoading()...)
	return tea.Batch(cmds...)
}

// syncTabBadges shows the count of new PRs on the tabs of watched sections
// the user hasn't opened since. Only PR sections are watched, so the other
// views show none.
func (m *Model) syncTabBadges() {
	badges := map[int]int{}
	if m.ctx.View == config.PRsView {
		for s, n := range m.watch.unseen {
			badges[s.GetId()] = n
		}
	}
	m.tabs.SetBadges(badges)
}

// markCurrentSectionSeen drops the badge of the section on screen.
func (m *Model) markCurrentSectionSeen() {
	if len(m.watch.unseen) == 0 || m.ctx.View != config.PRsView {
		return
	}
	curr := m.getCurrSection()
	if _, ok := m.watch.unseen[curr]; !ok {
		return
	}
	delete(m.watch.unseen, curr)
	m.syncTabBadges()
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

// withoutApproved leaves out the PRs the user approved, for a section that
// hides them: they aren't news. If the user's review is requested again,
// the PR counts as new again.
func withoutApproved(prs []data.WatchedPullRequest) []data.WatchedPullRequest {
	kept := make([]data.WatchedPullRequest, 0, len(prs))
	for _, pr := range prs {
		if !pr.IsApprovedByViewer() {
			kept = append(kept, pr)
		}
	}
	return kept
}
