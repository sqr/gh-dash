package tui

import (
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/footer"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/issueview"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prrow"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prssection"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prview"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/section"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/sidebar"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/tabs"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/keys"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

var (
	keyDown         = tea.KeyPressMsg{Code: 'j', Text: "j"}
	keyNextSection  = tea.KeyPressMsg{Code: 'l', Text: "l"}
	keyRefresh      = tea.KeyPressMsg{Code: 'r', Text: "r"}
	testPrUpdatedAt = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
)

// newWatchTestModel has two PR sections: "Mine" (on screen) and "Review",
// which has watch on.
func newWatchTestModel(t *testing.T) (*Model, *prssection.Model, *prssection.Model) {
	t.Helper()
	cfg, err := config.ParseConfig(config.Location{
		ConfigFlag:       "../config/testdata/test-config.yml",
		SkipGlobalConfig: true,
	})
	require.NoError(t, err)

	ctx := &context.ProgramContext{
		Config: &cfg,
		View:   config.PRsView,
	}
	ctx.Theme = theme.ParseTheme(ctx.Config)
	ctx.Styles = context.InitStyles(ctx.Theme)
	ctx.StartTask = func(task context.Task) tea.Cmd { return nil }

	sidebarModel := sidebar.NewModel()
	sidebarModel.UpdateProgramContext(ctx)

	m := &Model{
		ctx:          ctx,
		keys:         keys.Keys,
		footer:       footer.NewModel(ctx),
		prView:       prview.NewModel(ctx),
		issueSidebar: issueview.NewModel(ctx),
		sidebar:      sidebarModel,
		tabs:         tabs.NewModel(ctx),
		tasks:        map[string]context.Task{},
	}

	watch := true
	now := time.Now()
	mine := prssection.NewModel(0, ctx, config.PrsSectionConfig{
		Title:   "Mine",
		Filters: "author:@me",
	}, now, now)
	review := prssection.NewModel(1, ctx, config.PrsSectionConfig{
		Title:   "Review",
		Filters: "review-requested:@me",
		Watch:   &watch,
	}, now, now)
	m.prs = []section.Section{&mine, &review}
	m.watch.sections = map[section.Section]*sectionWatch{&review: {}}
	m.updateTabs()

	return m, &mine, &review
}

func testPrUrl(number int) string {
	return fmt.Sprintf("https://github.com/o/r/pull/%d", number)
}

func testPr(number int) prrow.Data {
	return prrow.Data{Primary: &data.PullRequestData{
		Id:        fmt.Sprintf("PR_%d", number),
		Number:    number,
		Title:     fmt.Sprintf("PR %d", number),
		Url:       testPrUrl(number),
		UpdatedAt: testPrUpdatedAt,
	}}
}

// deliverPage hands the section the result of its latest fetch, the way a
// finished fetch task does.
func deliverPage(m *Model, s *prssection.Model, prs ...prrow.Data) {
	taskId := s.LastFetch.TaskId
	if taskId == "" {
		taskId = fmt.Sprintf("initial_%d", s.Id)
		s.LastFetch.TaskId = taskId
	}
	m.tasks[taskId] = context.Task{Id: taskId}
	m.Update(constants.TaskFinishedMsg{
		SectionId:   s.Id,
		SectionType: s.Type,
		TaskId:      taskId,
		Msg: prssection.SectionPullRequestsFetchedMsg{
			Prs:        prs,
			TotalCount: len(prs),
			TaskId:     taskId,
		},
	})
}

func prUrls(s *prssection.Model) []string {
	urls := make([]string, 0, len(s.Prs))
	for _, pr := range s.Prs {
		urls = append(urls, pr.Primary.Url)
	}
	return urls
}

// watchFinds reports a watcher check of the section that found the given
// PRs. The first call only sets the baseline.
func watchFinds(m *Model, s section.Section, numbers ...int) tea.Cmd {
	prs := make([]data.WatchedPullRequest, 0, len(numbers))
	for _, n := range numbers {
		prs = append(prs, data.WatchedPullRequest{
			Number: n,
			Title:  fmt.Sprintf("PR %d", n),
			Url:    testPrUrl(n),
		})
	}
	return m.onWatchResult(watchResultMsg{
		section: s,
		filters: s.GetFilters(),
		prs:     prs,
	})
}

func TestWatchAlertRefreshesSectionKeepingRows(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	deliverPage(m, review, testPr(1))

	watchFinds(m, review, 1)
	require.Zero(t, m.tabs.Badge(review.Id), "the first check only sets the baseline")

	cmd := watchFinds(m, review, 2, 1)
	require.NotNil(t, cmd)
	require.Equal(t, 1, m.tabs.Badge(review.Id))

	// The section reloads in the background with its rows still on screen.
	require.True(t, review.GetIsLoading())
	require.False(t, review.Table.IsLoading(), "the table shouldn't be swapped for a spinner")
	require.Equal(t, []string{testPrUrl(1)}, prUrls(review))
	require.Len(t, review.Table.Rows, 1)

	deliverPage(m, review, testPr(2), testPr(1))
	require.Equal(t, []string{testPrUrl(2), testPrUrl(1)}, prUrls(review))
	require.False(t, review.GetIsLoading())
	require.Equal(t, 1, m.tabs.Badge(review.Id), "the badge stays until the tab is opened")
}

func TestWatchBadgeClearsWhenTheSectionIsOpened(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	deliverPage(m, review, testPr(1))
	watchFinds(m, review, 1)
	watchFinds(m, review, 2, 1)
	require.Equal(t, 1, m.tabs.Badge(review.Id))

	m.Update(keyDown)
	require.Equal(t, 1, m.tabs.Badge(review.Id),
		"a key press in another section leaves the badge")
	require.False(t, m.isWatchAlerting(), "any key press clears the terminal alert")

	m.Update(keyNextSection)
	require.Equal(t, review.Id, m.currSectionId)
	require.Zero(t, m.tabs.Badge(review.Id), "opening the section clears its badge")
}

func TestWatchBadgeOnSectionOnScreenClearsOnKeyPress(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1))
	watchFinds(m, review, 1)
	watchFinds(m, review, 2, 1)
	require.Equal(t, 1, m.tabs.Badge(review.Id))

	m.Update(keyDown)
	require.Zero(t, m.tabs.Badge(review.Id))
}

func TestWatchBadgesAccumulateAndShowOnlyInPrsView(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	deliverPage(m, review, testPr(1))
	watchFinds(m, review, 1)
	watchFinds(m, review, 2, 1)
	watchFinds(m, review, 3, 2, 1)
	require.Equal(t, 2, m.tabs.Badge(review.Id))

	m.ctx.View = config.IssuesView
	m.updateTabs()
	require.Zero(t, m.tabs.Badge(review.Id))

	m.ctx.View = config.PRsView
	m.updateTabs()
	require.Equal(t, 2, m.tabs.Badge(review.Id))
}

func TestRefreshKeepsSelectionOnTheSamePr(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1), testPr(3))
	review.NextRow()
	require.Equal(t, testPrUrl(3), review.GetCurrRow().GetUrl())

	watchFinds(m, review, 1, 3)
	watchFinds(m, review, 2, 1, 3)
	deliverPage(m, review, testPr(2), testPr(1), testPr(3))

	require.Equal(t, 2, review.CurrRow())
	require.Equal(t, testPrUrl(3), review.GetCurrRow().GetUrl())
}

func TestRefreshMovesToNeighbourWhenSelectedPrIsGone(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1), testPr(2), testPr(3))
	review.LastItem()

	review.ResetForRefresh(false)
	review.FetchNextPageSectionRows()
	deliverPage(m, review, testPr(1), testPr(2))

	require.Equal(t, 1, review.CurrRow(), "the selection is clamped to the rows left")
	require.Equal(t, testPrUrl(2), review.GetCurrRow().GetUrl())
}

func TestManualRefreshKeepsRowsOnScreen(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1), testPr(2))

	m.Update(keyRefresh)

	require.True(t, review.GetIsLoading())
	require.False(t, review.Table.IsLoading(), "the table shouldn't be swapped for a spinner")
	require.Equal(t, []string{testPrUrl(1), testPrUrl(2)}, prUrls(review))
}

func TestWatchRefreshKeepsDetailsOfUnchangedPrs(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	deliverPage(m, review, testPr(1), testPr(2))
	review.EnrichPR(
		data.EnrichedPullRequestData{Number: 1, Url: testPrUrl(1), Body: "details of 1"},
	)
	review.EnrichPR(
		data.EnrichedPullRequestData{Number: 2, Url: testPrUrl(2), Body: "details of 2"},
	)
	watchFinds(m, review, 1, 2)
	watchFinds(m, review, 3, 1, 2)

	changed := testPr(2)
	changed.Primary.UpdatedAt = testPrUpdatedAt.Add(time.Hour)
	deliverPage(m, review, testPr(3), testPr(1), changed)

	require.False(t, review.Prs[0].IsEnriched, "a new PR has no details yet")
	require.True(t, review.Prs[1].IsEnriched, "an unchanged PR keeps its details")
	require.Equal(t, "details of 1", review.Prs[1].Enriched.Body)
	require.False(t, review.Prs[2].IsEnriched, "a PR updated since keeps none")
}

func TestManualRefreshDropsDetails(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1))
	review.EnrichPR(
		data.EnrichedPullRequestData{Number: 1, Url: testPrUrl(1), Body: "details of 1"},
	)

	m.Update(keyRefresh)
	deliverPage(m, review, testPr(1))

	require.False(t, review.Prs[0].IsEnriched, "r fetches everything fresh")
}

func TestWatchRefreshLeavesThePreviewWhereItWas(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1))
	review.EnrichPR(
		data.EnrichedPullRequestData{Number: 1, Url: testPrUrl(1), Body: "details of 1"},
	)
	m.syncSidebar()
	m.prView.GoToActivityTab()
	activity := m.prView.SelectedTab()

	watchFinds(m, review, 1)
	watchFinds(m, review, 2, 1)
	deliverPage(m, review, testPr(2), testPr(1))

	require.Equal(t, testPrUrl(1), review.GetCurrRow().GetUrl())
	require.Equal(t, activity, m.prView.SelectedTab(),
		"the preview stays on the tab the user was reading")
}

func TestRefreshResetsThePreviewWhenTheSelectedPrIsGone(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1), testPr(2))
	m.syncSidebar()
	m.prView.GoToActivityTab()
	activity := m.prView.SelectedTab()

	m.Update(keyRefresh)
	deliverPage(m, review, testPr(2))

	require.Equal(t, testPrUrl(2), review.GetCurrRow().GetUrl())
	require.NotEqual(t, activity, m.prView.SelectedTab(),
		"a different PR opens on its first tab")
}
