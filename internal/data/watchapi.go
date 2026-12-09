package data

import (
	"context"
	"time"

	"charm.land/log/v2"
	graphql "github.com/cli/shurcooL-graphql"
)

// WatchedPullRequestsLimit is the most PRs one watch check looks at.
const WatchedPullRequestsLimit = 100

// watchTimeout bounds one watch check, so a request that never returns can't
// stop the section from being checked again.
const watchTimeout = 30 * time.Second

// WatchedPullRequest holds the few fields the PR watcher needs.
type WatchedPullRequest struct {
	Number     int
	Title      string
	Url        string
	Repository struct {
		NameWithOwner string
	}
	Commits LastCommitStatus `graphql:"commits(last: 1)"`
}

// CiState is the combined state of the checks on the PR's latest commit,
// such as SUCCESS, PENDING or FAILURE. It's empty when the commit has no
// checks.
func (pr WatchedPullRequest) CiState() string {
	if len(pr.Commits.Nodes) == 0 {
		return ""
	}
	return string(pr.Commits.Nodes[0].Commit.StatusCheckRollup.State)
}

// FetchWatchedPullRequests runs a section's search for the PR watcher. It
// asks only for what the watcher needs, so it stays cheap to run often.
func FetchWatchedPullRequests(query string, advancedSearch bool) ([]WatchedPullRequest, error) {
	if err := ensureSearchClient(); err != nil {
		return nil, err
	}

	var queryResult struct {
		Search struct {
			Nodes []struct {
				PullRequest WatchedPullRequest `graphql:"... on PullRequest"`
			}
		} `graphql:"search(type: $searchType, first: $limit, query: $query)"`
	}
	variables := map[string]any{
		"query":      graphql.String(makePullRequestsQuery(query, advancedSearch)),
		"searchType": getSearchType(advancedSearch),
		"limit":      graphql.Int(WatchedPullRequestsLimit),
	}
	log.Debug("Watching PRs", "query", query, "advancedSearch", advancedSearch)
	ctx, cancel := context.WithTimeout(context.Background(), watchTimeout)
	defer cancel()
	err := client.QueryWithContext(ctx, "WatchPullRequests", &queryResult, variables)
	if err != nil {
		return nil, err
	}

	prs := make([]WatchedPullRequest, 0, len(queryResult.Search.Nodes))
	for _, node := range queryResult.Search.Nodes {
		prs = append(prs, node.PullRequest)
	}
	return prs, nil
}
