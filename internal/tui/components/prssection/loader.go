package prssection

import (
	tea "charm.land/bubbletea/v2"
	log "charm.land/log/v2"

	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prrow"
)

// The PR list is shown as soon as the search returns. Two things are then
// loaded in the background, from the top of the list down:
//
//  1. Each PR's status (CI, review decision, mergeability, counts), which
//     GitHub computes per PR and which can take seconds on busy repositories.
//     PRs are fetched a few at a time, so one slow PR only holds up its own
//     batch and the first rows fill in first.
//  2. Once every status has arrived, each PR's details for the preview, so
//     opening a PR doesn't wait for them.
const (
	statusBatchSize          = 3
	maxStatusBatchesInFlight = 3
	maxDetailsInFlight       = 2
)

// BackgroundLoadMsg is the result of loading part of a section's PRs in the
// background: the statuses of a batch of PRs, or one PR's details.
type BackgroundLoadMsg struct {
	SectionId int

	statusIds []string
	statuses  map[string]data.PullRequestStatus

	detailsUrl string
	details    data.EnrichedPullRequestData

	err error
}

// IsDetails is whether the message carries a PR's details, as opposed to a
// batch of statuses.
func (msg BackgroundLoadMsg) IsDetails() bool {
	return msg.detailsUrl != ""
}

type backgroundLoads struct {
	statusQueue    []string
	statusInFlight int
	// statusRetried holds the PRs whose status fetch failed once already.
	statusRetried map[string]bool

	detailsQueue    []string
	detailsInFlight int
}

// BackgroundLoadsInFlight is how many background loads are running.
func (m *Model) BackgroundLoadsInFlight() int {
	return m.loads.statusInFlight + m.loads.detailsInFlight
}

// queueBackgroundLoads queues the statuses and details of the given PRs. With
// replace, they replace whatever was queued, as when the list is reloaded.
func (m *Model) queueBackgroundLoads(prs []prrow.Data, replace bool) tea.Cmd {
	if replace {
		m.loads.statusQueue = nil
		m.loads.statusRetried = nil
		m.loads.detailsQueue = nil
	}
	for _, pr := range prs {
		if pr.Primary == nil || pr.Primary.Id == "" {
			continue
		}
		m.loads.statusQueue = append(m.loads.statusQueue, pr.Primary.Id)
		m.loads.detailsQueue = append(m.loads.detailsQueue, pr.Primary.Url)
	}
	return m.pumpBackgroundLoads()
}

// pumpBackgroundLoads starts as many queued loads as are allowed at a time.
// Details wait until every queued status has arrived.
func (m *Model) pumpBackgroundLoads() tea.Cmd {
	var cmds []tea.Cmd
	for m.loads.statusInFlight < maxStatusBatchesInFlight && len(m.loads.statusQueue) > 0 {
		ids := m.nextStatusBatch()
		m.loads.statusInFlight++
		cmds = append(cmds, m.fetchStatusesCmd(ids))
	}
	if m.loads.statusInFlight > 0 || len(m.loads.statusQueue) > 0 {
		return tea.Batch(cmds...)
	}

	for m.loads.detailsInFlight < maxDetailsInFlight && len(m.loads.detailsQueue) > 0 {
		url := m.loads.detailsQueue[0]
		m.loads.detailsQueue = m.loads.detailsQueue[1:]
		pr := m.findPr(url)
		if pr == nil || pr.IsEnriched {
			continue
		}
		m.loads.detailsInFlight++
		cmds = append(cmds, m.fetchDetailsCmd(url))
	}
	return tea.Batch(cmds...)
}

// nextStatusBatch takes the next batch of PRs off the status queue. A PR
// whose status failed before goes in a batch of its own.
func (m *Model) nextStatusBatch() []string {
	queue := m.loads.statusQueue
	n := 0
	for n < min(statusBatchSize, len(queue)) {
		if m.loads.statusRetried[queue[n]] {
			if n == 0 {
				n = 1
			}
			break
		}
		n++
	}
	m.loads.statusQueue = queue[n:]
	return queue[:n:n]
}

func (m *Model) fetchStatusesCmd(ids []string) tea.Cmd {
	sectionId := m.Id
	return func() tea.Msg {
		statuses, err := data.FetchPullRequestStatuses(ids)
		return BackgroundLoadMsg{
			SectionId: sectionId,
			statusIds: ids,
			statuses:  statuses,
			err:       err,
		}
	}
}

func (m *Model) fetchDetailsCmd(url string) tea.Cmd {
	sectionId := m.Id
	return func() tea.Msg {
		details, err := data.FetchPullRequest(url)
		return BackgroundLoadMsg{
			SectionId:  sectionId,
			detailsUrl: url,
			details:    details,
			err:        err,
		}
	}
}

// onBackgroundLoad applies a background load's result and starts the next
// loads.
func (m *Model) onBackgroundLoad(msg BackgroundLoadMsg) tea.Cmd {
	if msg.IsDetails() {
		m.loads.detailsInFlight = max(m.loads.detailsInFlight-1, 0)
		if msg.err != nil {
			// Opening the PR fetches its details again.
			log.Warn("Preloading PR details failed", "url", msg.detailsUrl, "err", msg.err)
		} else {
			m.EnrichPR(msg.details)
		}
		return m.pumpBackgroundLoads()
	}

	m.loads.statusInFlight = max(m.loads.statusInFlight-1, 0)
	if msg.err != nil {
		log.Warn("Loading PR statuses failed", "count", len(msg.statusIds), "err", msg.err)
		m.retryStatuses(msg.statusIds)
	} else {
		for i := range m.Prs {
			pr := m.Prs[i].Primary
			if status, ok := msg.statuses[pr.Id]; ok {
				pr.ApplyStatus(status)
			}
		}
		m.Table.SetRows(m.BuildRows())
	}
	return m.pumpBackgroundLoads()
}

// retryStatuses queues the statuses of a failed batch once more, each PR in
// a batch of its own, so one PR that keeps failing doesn't fail the others.
// GitHub computes some of the status in the background, so a second try
// often works. A PR that fails twice keeps its placeholders until the list
// is reloaded.
func (m *Model) retryStatuses(ids []string) {
	if m.loads.statusRetried == nil {
		m.loads.statusRetried = map[string]bool{}
	}
	for _, id := range ids {
		if m.loads.statusRetried[id] || m.findPrById(id) == nil {
			continue
		}
		m.loads.statusRetried[id] = true
		m.loads.statusQueue = append(m.loads.statusQueue, id)
	}
}

func (m *Model) findPr(url string) *prrow.Data {
	for i := range m.Prs {
		if m.Prs[i].Primary != nil && m.Prs[i].Primary.Url == url {
			return &m.Prs[i]
		}
	}
	return nil
}

func (m *Model) findPrById(id string) *prrow.Data {
	for i := range m.Prs {
		if m.Prs[i].Primary != nil && m.Prs[i].Primary.Id == id {
			return &m.Prs[i]
		}
	}
	return nil
}
