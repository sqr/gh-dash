package prssection

import (
	"errors"
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prrow"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/tasks"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
	"github.com/dlvhdr/gh-dash/v4/internal/utils"
)

func newLoaderTestModel(t *testing.T, hideApproved bool) *Model {
	t.Helper()
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../../../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	require.NoError(t, err)
	ctx := &context.ProgramContext{Config: &cfg, View: config.PRsView}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)
	ctx.StartTask = func(task context.Task) tea.Cmd { return nil }

	m := NewModel(0, ctx, config.PrsSectionConfig{
		Title:        "Review",
		Filters:      "review-requested:@me",
		HideApproved: utils.BoolPtr(hideApproved),
	}, time.Now(), time.Now())
	return &m
}

func loaderTestPr(number int) prrow.Data {
	return loaderTestPrIn("o/r", number)
}

func loaderTestPrIn(repo string, number int) prrow.Data {
	return prrow.Data{Primary: &data.PullRequestData{
		Id:     fmt.Sprintf("PR_%s_%d", repo, number),
		Number: number,
		Title:  fmt.Sprintf("PR %d", number),
		Url:    fmt.Sprintf("https://github.com/%s/pull/%d", repo, number),
	}}
}

func approvedPr(number int) prrow.Data {
	pr := loaderTestPr(number)
	pr.Primary.ViewerLatestReviewState = "APPROVED"
	return pr
}

// deliver hands the section a first page of PRs, as its fetch would.
func deliver(m *Model, prs ...prrow.Data) {
	m.ResetPageInfo()
	m.LastFetch.TaskId = "fetch"
	m.Update(SectionPullRequestsFetchedMsg{
		Prs:        prs,
		TotalCount: len(prs),
		TaskId:     "fetch",
	})
}

func ids(prs ...int) []string {
	out := make([]string, 0, len(prs))
	for _, n := range prs {
		out = append(out, loaderTestPr(n).Primary.Id)
	}
	return out
}

func urls(m *Model) []string {
	out := make([]string, 0, len(m.Prs))
	for _, pr := range m.Prs {
		out = append(out, pr.Primary.Url)
	}
	return out
}

func statusesOf(numbers ...int) map[string]data.PullRequestStatus {
	statuses := map[string]data.PullRequestStatus{}
	for _, n := range numbers {
		var status data.PullRequestStatus
		status.Id = loaderTestPr(n).Primary.Id
		status.ReviewDecision = "REVIEW_REQUIRED"
		statuses[status.Id] = status
	}
	return statuses
}

func TestStatusesLoadInBatchesFromTheTop(t *testing.T) {
	m := newLoaderTestModel(t, false)
	var prs []prrow.Data
	for n := 1; n <= 11; n++ {
		prs = append(prs, loaderTestPr(n))
	}
	deliver(m, prs...)

	// 3 batches of 3 start right away; the last 2 PRs wait.
	require.Equal(t, maxStatusBatchesInFlight, m.loads.statusInFlight)
	require.Equal(t, ids(10, 11), m.loads.statusQueue)
	require.False(t, m.Prs[0].Primary.StatusLoaded, "the list shows before statuses")

	m.Update(
		BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1, 2, 3), statuses: statusesOf(1, 2, 3)},
	)
	require.True(t, m.Prs[0].Primary.StatusLoaded)
	require.True(t, m.Prs[2].Primary.StatusLoaded)
	require.False(t, m.Prs[3].Primary.StatusLoaded)
	require.Empty(t, m.loads.statusQueue, "a finished batch makes room for the next")
	require.Equal(t, maxStatusBatchesInFlight, m.loads.statusInFlight)
	require.Zero(t, m.loads.detailsInFlight, "details wait for every status")
}

func TestDetailsPreloadAfterStatusesTwoAtATime(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1), loaderTestPr(2), loaderTestPr(3))
	require.Equal(t, 1, m.loads.statusInFlight)

	m.Update(
		BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1, 2, 3), statuses: statusesOf(1, 2, 3)},
	)
	require.Equal(t, maxDetailsInFlight, m.loads.detailsInFlight)
	require.Equal(t, []string{loaderTestPr(3).Primary.Url}, m.loads.detailsQueue,
		"PRs 1 and 2 are loading, PR 3 waits")

	m.Update(BackgroundLoadMsg{
		SectionId:  m.Id,
		detailsUrl: loaderTestPr(1).Primary.Url,
		details:    data.EnrichedPullRequestData{Url: loaderTestPr(1).Primary.Url, Body: "one"},
	})
	require.True(t, m.Prs[0].IsEnriched)
	require.Equal(t, "one", m.Prs[0].Enriched.Body)
	require.Empty(t, m.loads.detailsQueue)
	require.Equal(t, maxDetailsInFlight, m.loads.detailsInFlight)
}

func TestDetailsSkipPrsAlreadyLoaded(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1), loaderTestPr(2))
	// The user opened PR 1, which loaded its details.
	m.EnrichPR(data.EnrichedPullRequestData{Url: loaderTestPr(1).Primary.Url})

	m.Update(BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1, 2), statuses: statusesOf(1, 2)})
	require.Equal(t, 1, m.loads.detailsInFlight, "only PR 2 needs its details")
	require.Empty(t, m.loads.detailsQueue)
}

func TestFailedStatusBatchRetriesEachPrOnItsOwn(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1), loaderTestPr(2))

	m.Update(BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1, 2), err: errors.New("502")})
	require.Equal(t, 2, m.loads.statusInFlight, "each PR is retried in its own batch")
	require.Empty(t, m.loads.statusQueue)

	m.Update(BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1), err: errors.New("502")})
	require.Empty(t, m.loads.statusQueue, "a PR is retried once")
	require.False(t, m.Prs[0].Primary.StatusLoaded)

	m.Update(BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(2), statuses: statusesOf(2)})
	require.True(t, m.Prs[1].Primary.StatusLoaded)
	require.Zero(t, m.loads.statusInFlight)
}

func TestReloadKeepsStatusUntilTheFreshOneArrives(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1))
	m.Update(BackgroundLoadMsg{SectionId: m.Id, statusIds: ids(1), statuses: statusesOf(1)})

	m.ResetForRefresh(false)
	deliver(m, loaderTestPr(2), loaderTestPr(1))

	require.False(t, m.Prs[0].Primary.StatusLoaded, "a new PR has no status yet")
	require.True(t, m.Prs[1].Primary.StatusLoaded, "a reloaded PR shows its last status")
	require.Equal(t, 1, m.loads.statusInFlight, "both are fetched again, in one batch")
	require.Empty(t, m.loads.statusQueue)
}

func TestHideApprovedLeavesOutApprovedPrs(t *testing.T) {
	m := newLoaderTestModel(t, true)
	rerequested := approvedPr(3)
	rerequested.Primary.ViewerReviewRequested = true

	deliver(m, loaderTestPr(1), approvedPr(2), rerequested)

	require.Equal(t, []string{loaderTestPr(1).Primary.Url, loaderTestPr(3).Primary.Url}, urls(m))
	require.Equal(t, 2, m.TotalCount, "the count leaves out hidden PRs")
}

func TestApprovedPrsShowWithoutHideApproved(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1), approvedPr(2))
	require.Len(t, m.Prs, 2)
}

func approveMsg(pr prrow.Data, ok bool) tasks.UpdatePRMsg {
	return tasks.UpdatePRMsg{
		PrNumber: pr.Primary.Number,
		PrUrl:    pr.Primary.Url,
		Approved: utils.BoolPtr(ok),
	}
}

func TestApprovingRemovesThePrAndSelectsTheNext(t *testing.T) {
	m := newLoaderTestModel(t, true)
	deliver(m, loaderTestPr(1), loaderTestPr(2), loaderTestPr(3))
	m.NextRow()
	require.Equal(t, loaderTestPr(2).Primary.Url, m.GetCurrRow().GetUrl())

	m.Update(approveMsg(loaderTestPr(2), true))

	require.Equal(t, []string{loaderTestPr(1).Primary.Url, loaderTestPr(3).Primary.Url}, urls(m))
	require.Equal(t, loaderTestPr(3).Primary.Url, m.GetCurrRow().GetUrl())
	require.Equal(t, 2, m.TotalCount)
}

func TestApprovingTheLastPrSelectsTheOneBefore(t *testing.T) {
	m := newLoaderTestModel(t, true)
	deliver(m, loaderTestPr(1), loaderTestPr(2))
	m.LastItem()

	m.Update(approveMsg(loaderTestPr(2), true))

	require.Equal(t, loaderTestPr(1).Primary.Url, m.GetCurrRow().GetUrl())
}

func TestApprovingAnotherPrKeepsTheSelection(t *testing.T) {
	m := newLoaderTestModel(t, true)
	deliver(m, loaderTestPr(1), loaderTestPr(2), loaderTestPr(3))
	m.LastItem()

	m.Update(approveMsg(loaderTestPr(1), true))

	require.Equal(t, loaderTestPr(3).Primary.Url, m.GetCurrRow().GetUrl())
}

func TestFailedApprovalKeepsThePr(t *testing.T) {
	m := newLoaderTestModel(t, true)
	deliver(m, loaderTestPr(1), loaderTestPr(2))

	m.Update(approveMsg(loaderTestPr(1), false))

	require.Len(t, m.Prs, 2)
	require.Empty(t, m.Prs[0].Primary.ViewerLatestReviewState)
}

func TestApprovingWithoutHideApprovedKeepsThePr(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1), loaderTestPr(2))

	m.Update(approveMsg(loaderTestPr(1), true))

	require.Len(t, m.Prs, 2)
	require.Equal(t, "APPROVED", m.Prs[0].Primary.ViewerLatestReviewState)
}

func TestUpdatesMatchPrsByUrlNotJustNumber(t *testing.T) {
	m := newLoaderTestModel(t, true)
	api := loaderTestPrIn("acme/api", 12)
	web := loaderTestPrIn("acme/web", 12)
	deliver(m, api, web)

	m.Update(approveMsg(web, true))

	require.Equal(t, []string{api.Primary.Url}, urls(m),
		"only the approved PR goes, not every PR numbered 12")
}

func TestDetailsMatchPrsByUrlNotJustNumber(t *testing.T) {
	m := newLoaderTestModel(t, false)
	api := loaderTestPrIn("acme/api", 12)
	web := loaderTestPrIn("acme/web", 12)
	deliver(m, api, web)

	m.EnrichPR(data.EnrichedPullRequestData{Number: 12, Url: web.Primary.Url, Body: "web"})

	require.False(t, m.Prs[0].IsEnriched)
	require.True(t, m.Prs[1].IsEnriched)
}

func TestResultsForAnotherSectionAreIgnored(t *testing.T) {
	m := newLoaderTestModel(t, false)
	deliver(m, loaderTestPr(1))
	require.Equal(t, 1, m.BackgroundLoadsInFlight())

	m.Update(BackgroundLoadMsg{SectionId: m.Id + 1, statusIds: ids(1), statuses: statusesOf(1)})

	require.Equal(t, 1, m.BackgroundLoadsInFlight())
	require.False(t, m.Prs[0].Primary.StatusLoaded)
}
