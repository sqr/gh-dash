package tui

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/data"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/prssection"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/components/tasks"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/constants"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/context"
	"github.com/dlvhdr/gh-dash/v4/internal/utils"
)

// approveInDashboard reports a finished approval of the PR, as the approve
// task does.
func approveInDashboard(m *Model, s *prssection.Model, number int, ok bool) {
	taskId := "approve"
	m.tasks[taskId] = context.Task{Id: taskId}
	m.Update(constants.TaskFinishedMsg{
		SectionId:   s.Id,
		SectionType: s.Type,
		TaskId:      taskId,
		Msg: tasks.UpdatePRMsg{
			PrNumber: number,
			PrUrl:    testPrUrl(number),
			Approved: utils.BoolPtr(ok),
		},
	})
}

func TestApprovingInTheDashboardMovesThePreviewToTheNextPr(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	hide := true
	review.Config.HideApproved = &hide
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1), testPr(2), testPr(3))
	m.syncSidebar()
	m.prView.GoToActivityTab()
	activity := m.prView.SelectedTab()

	approveInDashboard(m, review, 1, true)

	require.Equal(t, []string{testPrUrl(2), testPrUrl(3)}, prUrls(review))
	require.Equal(t, testPrUrl(2), review.GetCurrRow().GetUrl())
	require.NotEqual(t, activity, m.prView.SelectedTab(),
		"the preview moved to the next PR, which opens on its first tab")
}

func TestBackgroundLoadsLeaveThePreviewWhereItWas(t *testing.T) {
	m, _, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, review, testPr(1))
	m.syncSidebar()
	m.prView.GoToActivityTab()
	activity := m.prView.SelectedTab()

	// A batch of statuses arriving for the section on screen.
	m.Update(prssection.BackgroundLoadMsg{SectionId: review.Id})

	require.Equal(t, activity, m.prView.SelectedTab())
}

func TestWatcherIgnoresApprovedPrs(t *testing.T) {
	var approved, rerequested, open data.WatchedPullRequest
	approved.Number = 1
	approved.ViewerLatestReview.State = "APPROVED"
	rerequested.Number = 2
	rerequested.ViewerLatestReview.State = "APPROVED"
	rerequested.ReviewRequests.Nodes = make([]struct {
		RequestedReviewer struct {
			User struct {
				IsViewer bool
			} `graphql:"... on User"`
		}
	}, 1)
	rerequested.ReviewRequests.Nodes[0].RequestedReviewer.User.IsViewer = true
	open.Number = 3

	kept := withoutApproved([]data.WatchedPullRequest{approved, rerequested, open})

	require.Len(t, kept, 2)
	require.Equal(t, 2, kept[0].Number)
	require.Equal(t, 3, kept[1].Number)
}

func TestBackgroundResultsReachOnlyTheirSectionOnce(t *testing.T) {
	m, mine, review := newWatchTestModel(t)
	m.setCurrSectionId(review.Id)
	deliverPage(m, mine, testPr(9))
	deliverPage(m, review, testPr(1), testPr(2), testPr(3), testPr(4))
	require.Equal(t, 2, review.BackgroundLoadsInFlight(), "two status batches: 1-3 and 4")

	// A result for the section on screen is handled once, not twice.
	m.Update(prssection.BackgroundLoadMsg{SectionId: review.Id})
	require.Equal(t, 1, review.BackgroundLoadsInFlight())

	// A result for another section doesn't touch the one on screen.
	m.Update(prssection.BackgroundLoadMsg{SectionId: mine.Id})
	require.Equal(t, 1, review.BackgroundLoadsInFlight())
}
