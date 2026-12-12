package data

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsApprovedByViewer(t *testing.T) {
	cases := []struct {
		name      string
		state     string
		requested bool
		want      bool
	}{
		{name: "not reviewed", state: "", want: false},
		{name: "approved", state: "APPROVED", want: true},
		{
			name:      "approved, then review requested again",
			state:     "APPROVED",
			requested: true,
			want:      false,
		},
		{name: "commented", state: "COMMENTED", want: false},
		{name: "changes requested", state: "CHANGES_REQUESTED", want: false},
		{name: "approval dismissed", state: "DISMISSED", want: false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pr := PullRequestData{
				ViewerLatestReviewState: c.state,
				ViewerReviewRequested:   c.requested,
			}
			require.Equal(t, c.want, pr.IsApprovedByViewer())

			var watched WatchedPullRequest
			watched.ViewerLatestReview.State = c.state
			if c.requested {
				watched.ReviewRequests.Nodes = make([]struct {
					RequestedReviewer struct {
						User struct {
							IsViewer bool
						} `graphql:"... on User"`
					}
				}, 1)
				watched.ReviewRequests.Nodes[0].RequestedReviewer.User.IsViewer = true
			}
			require.Equal(t, c.want, watched.IsApprovedByViewer())
		})
	}
}

func TestListNodeToPullRequestData(t *testing.T) {
	var node pullRequestListNode
	node.Id = "PR_1"
	node.Number = 7
	node.Url = "https://github.com/o/r/pull/7"
	node.Repository.NameWithOwner = "o/r"
	node.ViewerLatestReview.State = "APPROVED"
	node.ReviewRequests.TotalCount = 2
	node.ReviewRequests.Nodes = make([]struct {
		RequestedReviewer struct {
			User struct {
				IsViewer bool
			} `graphql:"... on User"`
		}
	}, 2)
	node.ReviewRequests.Nodes[1].RequestedReviewer.User.IsViewer = true

	pr := node.toPullRequestData()

	require.Equal(t, "PR_1", pr.Id)
	require.Equal(t, 7, pr.Number)
	require.Equal(t, "o/r", pr.Repository.NameWithOwner)
	require.Equal(t, "APPROVED", pr.ViewerLatestReviewState)
	require.True(t, pr.ViewerReviewRequested)
	require.Equal(t, 2, pr.ReviewRequests.TotalCount)
	require.False(t, pr.StatusLoaded, "the status comes from a second query")
}

func TestApplyAndCopyStatus(t *testing.T) {
	var status PullRequestStatus
	status.ReviewDecision = "APPROVED"
	status.Mergeable = "CONFLICTING"
	status.MergeStateStatus = "DIRTY"
	status.Additions = 10
	status.Deletions = 3
	status.Comments.TotalCount = 4
	status.LinkedIssues.TotalCount = 1
	status.Repository.BranchProtectionRules.Nodes = make(
		[]BranchProtectionRuleNode, 1)
	status.Repository.BranchProtectionRules.Nodes[0].RequiredApprovingReviewCount = 2

	var loaded PullRequestData
	loaded.ApplyStatus(status)
	require.True(t, loaded.StatusLoaded)
	require.Equal(t, "CONFLICTING", loaded.Mergeable)
	require.Equal(t, 4, loaded.Comments.TotalCount)

	var reloaded PullRequestData
	reloaded.CopyStatusFrom(loaded)
	require.True(t, reloaded.StatusLoaded)
	require.Equal(t, loaded.ReviewDecision, reloaded.ReviewDecision)
	require.Equal(t, loaded.MergeStateStatus, reloaded.MergeStateStatus)
	require.Equal(t, loaded.Additions, reloaded.Additions)
	require.Equal(t, loaded.LinkedIssues, reloaded.LinkedIssues)
	require.Equal(
		t,
		2,
		reloaded.Repository.BranchProtectionRules.Nodes[0].RequiredApprovingReviewCount,
	)

	var fresh PullRequestData
	fresh.CopyStatusFrom(PullRequestData{})
	require.False(t, fresh.StatusLoaded, "nothing to copy from a PR without status")
}
