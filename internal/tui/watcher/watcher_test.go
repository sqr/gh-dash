package watcher

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	graphql "github.com/cli/shurcooL-graphql"
	"github.com/stretchr/testify/require"

	"github.com/dlvhdr/gh-dash/v4/internal/data"
)

func pr(number int, ci string) data.WatchedPullRequest {
	p := data.WatchedPullRequest{
		Number: number,
		Title:  "PR",
		Url:    fmt.Sprintf("https://github.com/o/r/pull/%d", number),
	}
	p.Repository.NameWithOwner = "o/r"
	if ci != "" {
		p.Commits.Nodes = make([]struct {
			Commit struct {
				StatusCheckRollup struct {
					State graphql.String
				}
			}
		}, 1)
		p.Commits.Nodes[0].Commit.StatusCheckRollup.State = graphql.String(ci)
	}
	return p
}

func numbers(prs []data.WatchedPullRequest) []int {
	out := []int{}
	for _, p := range prs {
		out = append(out, p.Number)
	}
	return out
}

func TestTrackerDoesNotReportBacklog(t *testing.T) {
	var tr Tracker
	require.Empty(t, tr.Update("f", false, []data.WatchedPullRequest{pr(1, ""), pr(2, "")}))
	require.Empty(t, tr.Update("f", false, []data.WatchedPullRequest{pr(1, ""), pr(2, "")}))
}

func TestTrackerReportsNewPRsOnce(t *testing.T) {
	var tr Tracker
	tr.Update("f", false, []data.WatchedPullRequest{pr(1, "")})

	fresh := tr.Update("f", false, []data.WatchedPullRequest{pr(2, ""), pr(1, "")})
	require.Equal(t, []int{2}, numbers(fresh))

	require.Empty(t, tr.Update("f", false, []data.WatchedPullRequest{pr(2, ""), pr(1, "")}))
}

func TestTrackerReportsPRsThatComeBack(t *testing.T) {
	var tr Tracker
	tr.Update("f", false, []data.WatchedPullRequest{pr(1, "")})
	require.Empty(t, tr.Update("f", false, nil))
	require.Equal(t, []int{1}, numbers(tr.Update("f", false, []data.WatchedPullRequest{pr(1, "")})))
}

func TestTrackerStartsOverWhenFiltersChange(t *testing.T) {
	var tr Tracker
	tr.Update("f", false, []data.WatchedPullRequest{pr(1, "")})
	require.Empty(t, tr.Update("g", false, []data.WatchedPullRequest{pr(1, ""), pr(2, "")}))
	require.Equal(t, []int{3}, numbers(tr.Update("g", false,
		[]data.WatchedPullRequest{pr(1, ""), pr(2, ""), pr(3, "")})))
}

func TestTrackerRequireGreen(t *testing.T) {
	var tr Tracker
	// 1 is green and 2 is still running when watching starts.
	require.Empty(
		t,
		tr.Update("f", true, []data.WatchedPullRequest{pr(1, "SUCCESS"), pr(2, "PENDING")}),
	)

	// A new PR isn't reported until its checks pass.
	require.Empty(t, tr.Update("f", true, []data.WatchedPullRequest{
		pr(1, "SUCCESS"), pr(2, "PENDING"), pr(3, "PENDING"),
	}))
	require.Empty(t, tr.Update("f", true, []data.WatchedPullRequest{
		pr(1, "SUCCESS"), pr(2, "FAILURE"), pr(3, "PENDING"),
	}))

	// 2 was running at startup and 3 is new: both are reported once green.
	fresh := tr.Update("f", true, []data.WatchedPullRequest{
		pr(1, "SUCCESS"), pr(2, "SUCCESS"), pr(3, "SUCCESS"),
	})
	require.Equal(t, []int{2, 3}, numbers(fresh))

	// A rerun that goes from pending back to green isn't reported again.
	require.Empty(t, tr.Update("f", true, []data.WatchedPullRequest{
		pr(1, "SUCCESS"), pr(2, "PENDING"), pr(3, "SUCCESS"),
	}))
	require.Empty(t, tr.Update("f", true, []data.WatchedPullRequest{
		pr(1, "SUCCESS"), pr(2, "SUCCESS"), pr(3, "SUCCESS"),
	}))
}

func TestTrackerRequireGreenReportsPRsWithoutChecks(t *testing.T) {
	var tr Tracker
	tr.Update("f", true, nil)
	require.Equal(t, []int{1}, numbers(tr.Update("f", true, []data.WatchedPullRequest{pr(1, "")})))
}

func TestIsReady(t *testing.T) {
	for state, want := range map[string]bool{
		"":         true,
		"SUCCESS":  true,
		"PENDING":  false,
		"EXPECTED": false,
		"FAILURE":  false,
		"ERROR":    false,
	} {
		require.Equal(t, want, IsReady(pr(1, state), true), state)
		require.True(t, IsReady(pr(1, state), false), state)
	}
}

func TestDescribe(t *testing.T) {
	one := pr(7, "")
	one.Title = "Fix it"
	require.Equal(t, "o/r#7 Fix it (Review)", Describe("Review", []data.WatchedPullRequest{one}))
	require.Equal(
		t,
		"2 new PRs in Review",
		Describe("Review", []data.WatchedPullRequest{pr(1, ""), pr(2, "")}),
	)
}

func TestStatusSequences(t *testing.T) {
	seq := BlockedStatus("gh-dash: Review", "o/r#7 Fix it")
	require.True(t, strings.HasPrefix(seq, "\x1b]7501;state=blocked:kind=question:app=gh-dash:"))
	require.True(t, strings.HasSuffix(seq, "\x1b\\"))
	require.Contains(t, seq, "title="+base64.StdEncoding.EncodeToString([]byte("gh-dash: Review")))
	require.Contains(t, seq, "msg="+base64.StdEncoding.EncodeToString([]byte("o/r#7 Fix it")))

	require.Equal(t, "\x1b]7501;state=clear:app=gh-dash\x1b\\", ClearedStatus())
}

func TestSummarize(t *testing.T) {
	one := pr(7, "")
	one.Title = "Fix it"

	title, msg := Summarize([]Alert{{Section: "Review", PRs: []data.WatchedPullRequest{one}}})
	require.Equal(t, "gh-dash: Review", title)
	require.Equal(t, "o/r#7 Fix it (Review)", msg)

	title, msg = Summarize([]Alert{
		{Section: "Review", PRs: []data.WatchedPullRequest{pr(1, "")}},
		{Section: "Review", PRs: []data.WatchedPullRequest{pr(2, "")}},
	})
	require.Equal(t, "gh-dash: Review", title)
	require.Equal(t, "New PRs in Review", msg)

	title, msg = Summarize([]Alert{
		{Section: "Review", PRs: []data.WatchedPullRequest{pr(1, ""), pr(2, "")}},
		{Section: "Green", PRs: []data.WatchedPullRequest{pr(3, "")}},
		{Section: "Review", PRs: []data.WatchedPullRequest{pr(4, "")}},
	})
	require.Equal(t, "gh-dash", title)
	require.Equal(t, "New PRs in Review, Green", msg)
}
