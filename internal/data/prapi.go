package data

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"charm.land/log/v2"
	gh "github.com/cli/go-gh/v2/pkg/api"
	graphql "github.com/cli/shurcooL-graphql"
	checks "github.com/dlvhdr/x/gh-checks"
	"github.com/shurcooL/githubv4"

	"github.com/dlvhdr/gh-dash/v4/internal/config"
	"github.com/dlvhdr/gh-dash/v4/internal/tui/theme"
)

type SuggestedReviewer struct {
	IsAuthor    bool
	IsCommenter bool
	Reviewer    struct {
		Login string
	}
}

type EnrichedPullRequestData struct {
	Url     string
	Number  int
	Title   string
	Body    string
	State   string
	IsDraft bool
	Author  struct {
		Login string
	}
	AuthorAssociation string
	UpdatedAt         time.Time
	CreatedAt         time.Time
	Mergeable         string
	ReviewDecision    string
	Additions         int
	Deletions         int
	HeadRefName       string
	BaseRefName       string
	HeadRepository    struct {
		Name string
	}
	HeadRef struct {
		Name string
	}
	Labels             PRLabels  `graphql:"labels(first: 6)"`
	Assignees          Assignees `graphql:"assignees(first: 3)"`
	Repository         Repository
	Commits            LastCommitWithStatusChecks `graphql:"commits(last: 1)"`
	AllCommits         AllCommits                 `graphql:"allCommits: commits(last: 100)"`
	Comments           CommentsWithBody           `graphql:"comments(last: 50, orderBy: { field: UPDATED_AT, direction: DESC })"`
	ReviewThreads      ReviewThreadsWithComments  `graphql:"reviewThreads(last: 50)"`
	ReviewRequests     ReviewRequests             `graphql:"reviewRequests(last: 100)"`
	Reviews            Reviews                    `graphql:"reviews(last: 100)"`
	SuggestedReviewers []SuggestedReviewer
	Files              ChangedFiles `graphql:"files(first: 20)"`
}

// PullRequestData is a PR as the PR list shows it. It's loaded in two steps:
// the list query (SearchPullRequests) fetches what GitHub returns quickly,
// and FetchPullRequestStatuses fetches the rest, which GitHub computes for
// each PR and can take seconds per PR on busy repositories. StatusLoaded
// says whether the second step's fields are filled in.
type PullRequestData struct {
	Id     string
	Number int
	Title  string
	Author struct {
		Login string
	}
	AuthorAssociation string
	UpdatedAt         time.Time
	CreatedAt         time.Time
	Url               string
	State             string
	Mergeable         string
	ReviewDecision    string
	Additions         int
	Deletions         int
	HeadRefName       string
	BaseRefName       string
	HeadRepository    struct {
		Name string
	}
	HeadRef struct {
		Name string
	}
	Repository       Repository
	Assignees        Assignees            `graphql:"assignees(first: 3)"`
	Comments         Comments             `graphql:"comments"`
	ReviewThreads    ReviewThreads        `graphql:"reviewThreads"`
	Reviews          ReviewsNumber        `graphql:"reviews"`
	ReviewRequests   ReviewRequestsNumber `graphql:"reviewRequests"`
	IsDraft          bool
	IsInMergeQueue   bool
	Commits          LastCommitStatus `graphql:"commits(last: 1)"`
	Labels           PRLabels         `graphql:"labels(first: 6)"`
	MergeStateStatus MergeStateStatus `graphql:"mergeStateStatus"`
	// LinkedIssues is the issues the PR will close when merged, or that it closed.
	LinkedIssues LinkedIssues `graphql:"closingIssuesReferences"`

	// ViewerLatestReviewState is the state of the viewer's latest review of
	// the PR, such as APPROVED, or empty if they haven't reviewed it.
	ViewerLatestReviewState string
	// ViewerReviewRequested is whether the viewer's review is requested,
	// personally rather than through a team, and not given yet.
	ViewerReviewRequested bool
	// StatusLoaded is whether the fields FetchPullRequestStatuses fetches
	// are filled in.
	StatusLoaded bool
}

// IsApprovedByViewer is whether the viewer approved the PR and their review
// hasn't been requested again since. An approval that was dismissed doesn't
// count.
func (data PullRequestData) IsApprovedByViewer() bool {
	return data.ViewerLatestReviewState == "APPROVED" && !data.ViewerReviewRequested
}

// pullRequestListNode is what the PR list query fetches for each PR: the
// fields GitHub can return quickly.
type pullRequestListNode struct {
	Id                string
	Number            int
	Title             string
	Author            struct{ Login string }
	AuthorAssociation string
	UpdatedAt         time.Time
	CreatedAt         time.Time
	Url               string
	State             string
	HeadRefName       string
	BaseRefName       string
	IsDraft           bool
	Repository        struct {
		Name          string
		Owner         Owner
		NameWithOwner string
		IsArchived    bool
	}
	Assignees          Assignees `graphql:"assignees(first: 3)"`
	Labels             PRLabels  `graphql:"labels(first: 6)"`
	ViewerLatestReview struct {
		State string
	}
	ReviewRequests struct {
		TotalCount int
		Nodes      []struct {
			RequestedReviewer struct {
				User struct {
					IsViewer bool
				} `graphql:"... on User"`
			}
		}
	} `graphql:"reviewRequests(first: 20)"`
}

func (n pullRequestListNode) toPullRequestData() PullRequestData {
	pr := PullRequestData{
		Id:                      n.Id,
		Number:                  n.Number,
		Title:                   n.Title,
		Author:                  n.Author,
		AuthorAssociation:       n.AuthorAssociation,
		UpdatedAt:               n.UpdatedAt,
		CreatedAt:               n.CreatedAt,
		Url:                     n.Url,
		State:                   n.State,
		HeadRefName:             n.HeadRefName,
		BaseRefName:             n.BaseRefName,
		IsDraft:                 n.IsDraft,
		Assignees:               n.Assignees,
		Labels:                  n.Labels,
		ViewerLatestReviewState: n.ViewerLatestReview.State,
		ReviewRequests:          ReviewRequestsNumber{TotalCount: n.ReviewRequests.TotalCount},
	}
	pr.Repository.Name = n.Repository.Name
	pr.Repository.Owner = n.Repository.Owner
	pr.Repository.NameWithOwner = n.Repository.NameWithOwner
	pr.Repository.IsArchived = n.Repository.IsArchived
	for _, request := range n.ReviewRequests.Nodes {
		if request.RequestedReviewer.User.IsViewer {
			pr.ViewerReviewRequested = true
		}
	}
	return pr
}

// PullRequestStatus is the part of a PR that GitHub computes for each PR,
// fetched by FetchPullRequestStatuses after the list.
type PullRequestStatus struct {
	Id               string
	ReviewDecision   string
	Mergeable        string
	MergeStateStatus MergeStateStatus `graphql:"mergeStateStatus"`
	IsInMergeQueue   bool
	Additions        int
	Deletions        int
	HeadRepository   struct {
		Name string
	}
	HeadRef struct {
		Name string
	}
	Repository struct {
		BranchProtectionRules BranchProtectionRules `graphql:"branchProtectionRules(first: 1)"`
	}
	Comments      Comments         `graphql:"comments"`
	ReviewThreads ReviewThreads    `graphql:"reviewThreads"`
	Reviews       ReviewsNumber    `graphql:"reviews"`
	Commits       LastCommitStatus `graphql:"commits(last: 1)"`
	LinkedIssues  LinkedIssues     `graphql:"closingIssuesReferences"`
}

// ApplyStatus fills in the fields FetchPullRequestStatuses fetched.
func (data *PullRequestData) ApplyStatus(status PullRequestStatus) {
	data.ReviewDecision = status.ReviewDecision
	data.Mergeable = status.Mergeable
	data.MergeStateStatus = status.MergeStateStatus
	data.IsInMergeQueue = status.IsInMergeQueue
	data.Additions = status.Additions
	data.Deletions = status.Deletions
	data.HeadRepository = status.HeadRepository
	data.HeadRef = status.HeadRef
	data.Repository.BranchProtectionRules = status.Repository.BranchProtectionRules
	data.Comments = status.Comments
	data.ReviewThreads = status.ReviewThreads
	data.Reviews = status.Reviews
	data.Commits = status.Commits
	data.LinkedIssues = status.LinkedIssues
	data.StatusLoaded = true
}

// CopyStatusFrom fills in the fields FetchPullRequestStatuses fetches from an
// earlier copy of the same PR, so a reloaded PR shows them until fresh ones
// arrive.
func (data *PullRequestData) CopyStatusFrom(old PullRequestData) {
	if !old.StatusLoaded {
		return
	}
	var status PullRequestStatus
	status.ReviewDecision = old.ReviewDecision
	status.Mergeable = old.Mergeable
	status.MergeStateStatus = old.MergeStateStatus
	status.IsInMergeQueue = old.IsInMergeQueue
	status.Additions = old.Additions
	status.Deletions = old.Deletions
	status.HeadRepository = old.HeadRepository
	status.HeadRef = old.HeadRef
	status.Repository.BranchProtectionRules = old.Repository.BranchProtectionRules
	status.Comments = old.Comments
	status.ReviewThreads = old.ReviewThreads
	status.Reviews = old.Reviews
	status.Commits = old.Commits
	status.LinkedIssues = old.LinkedIssues
	data.ApplyStatus(status)
}

type LinkedIssues struct {
	TotalCount int
}

type LastCommitStatus struct {
	// TotalCount is the number of commits in the PR.
	TotalCount int
	Nodes      []struct {
		Commit struct {
			StatusCheckRollup struct {
				State graphql.String
			}
		}
	}
}

type CheckRun struct {
	Name       graphql.String
	Status     graphql.String
	Conclusion checks.CheckRunState
	CheckSuite struct {
		Creator struct {
			Login graphql.String
		}
		WorkflowRun struct {
			Workflow struct {
				Name graphql.String
			}
		}
	}
}

type StatusContext struct {
	Context graphql.String
	State   graphql.String
	Creator struct {
		Login graphql.String
	}
}

type CheckSuiteNode struct {
	Status     graphql.String
	Conclusion graphql.String

	App struct {
		Name graphql.String
	}

	WorkflowRun struct {
		Workflow struct {
			Name graphql.String
		}
	}

	CheckRuns struct {
		TotalCount graphql.Int
	}
}

type CheckSuites struct {
	TotalCount graphql.Int
	Nodes      []CheckSuiteNode
}

type StatusCheckRollupStats struct {
	State    checks.CommitState
	Contexts struct {
		TotalCount                 graphql.Int
		CheckRunCount              graphql.Int
		CheckRunCountsByState      []ContextCountByState
		StatusContextCount         graphql.Int
		StatusContextCountsByState []ContextCountByState
	} `graphql:"contexts(last: 1)"`
}

type AllCommits struct {
	Nodes []struct {
		Commit struct {
			AbbreviatedOid  string
			CommittedDate   time.Time
			MessageHeadline string
			Author          struct {
				Name string
				User struct {
					Login string
				}
			}
			StatusCheckRollup StatusCheckRollupStats
		}
	}
}

type LastCommitWithStatusChecks struct {
	Nodes []struct {
		Commit struct {
			Deployments struct {
				Nodes []struct {
					Task        graphql.String
					Description graphql.String
				}
			} `graphql:"deployments(last: 10)"`
			CommitUrl         graphql.String
			StatusCheckRollup struct {
				State    graphql.String
				Contexts struct {
					TotalCount                 graphql.Int
					CheckRunCount              graphql.Int
					CheckRunCountsByState      []ContextCountByState
					StatusContextCount         graphql.Int
					StatusContextCountsByState []ContextCountByState
					Nodes                      []struct {
						Typename      graphql.String `graphql:"__typename"`
						CheckRun      CheckRun       `graphql:"... on CheckRun"`
						StatusContext StatusContext  `graphql:"... on StatusContext"`
					}
				} `graphql:"contexts(last: 100)"`
			}
			// CheckSuites are fetched separately from StatusCheckRollup because
			// workflows awaiting approval (conclusion ACTION_REQUIRED) and workflows
			// still queued have no CheckRun objects yet, so they don’t appear in
			// StatusCheckRollup.contexts.
			CheckSuites CheckSuites `graphql:"checkSuites(last: 20)"`
		}
	}
	TotalCount int
}

type CommentsWithBody struct {
	TotalCount graphql.Int
	Nodes      []Comment
}

type ContextCountByState = struct {
	Count graphql.Int
	State checks.CheckRunState
}

type Commits struct {
	Nodes []struct {
		Commit struct {
			Deployments struct {
				Nodes []struct {
					Task        graphql.String
					Description graphql.String
				}
			} `graphql:"deployments(last: 10)"`
			CommitUrl         graphql.String
			StatusCheckRollup struct {
				State graphql.String
			}
		}
	}
	TotalCount int
}

type Comment struct {
	Author struct {
		Login string
	}
	Body      string
	UpdatedAt time.Time
}

type ReviewComment struct {
	Author struct {
		Login string
	}
	Body      string
	UpdatedAt time.Time
	StartLine int
	Line      int
}

type ReviewComments struct {
	Nodes      []ReviewComment
	TotalCount int
}

type Comments struct {
	TotalCount int
}

type ReviewThreads struct {
	TotalCount int
}

type Review struct {
	Author struct {
		Login string
	}
	Body      string
	State     string
	UpdatedAt time.Time
}

type ReviewsNumber struct {
	TotalCount int
}

type Reviews struct {
	TotalCount int
	Nodes      []Review
}

type ReviewThreadWithComments struct {
	Id           string
	IsOutdated   bool
	IsResolved   bool
	OriginalLine int
	StartLine    int
	Line         int
	Path         string
	Comments     ReviewComments `graphql:"comments(first: 20)"`
}

type ReviewThreadsWithComments struct {
	Nodes []ReviewThreadWithComments
}

// UnresolvedCount is the number of the PR's review threads that aren't resolved, outdated ones included -- out of the
// last 50 threads, which is all the enriched query fetches.
func (t ReviewThreadsWithComments) UnresolvedCount() int {
	count := 0
	for _, thread := range t.Nodes {
		if !thread.IsResolved {
			count++
		}
	}
	return count
}

type ChangedFile struct {
	Additions  int
	Deletions  int
	Path       string
	ChangeType string
}

type ChangedFiles struct {
	TotalCount int
	Nodes      []ChangedFile
}

type RequestedReviewerUser struct {
	Login string `graphql:"login"`
}

type RequestedReviewerTeam struct {
	Slug string `graphql:"slug"`
	Name string `graphql:"name"`
}

type RequestedReviewerBot struct {
	Login string `graphql:"login"`
}

type RequestedReviewerMannequin struct {
	Login string `graphql:"login"`
}

type ReviewRequestNode struct {
	AsCodeOwner       bool `graphql:"asCodeOwner"`
	RequestedReviewer struct {
		User      RequestedReviewerUser      `graphql:"... on User"`
		Team      RequestedReviewerTeam      `graphql:"... on Team"`
		Bot       RequestedReviewerBot       `graphql:"... on Bot"`
		Mannequin RequestedReviewerMannequin `graphql:"... on Mannequin"`
	} `graphql:"requestedReviewer"`
}

type ReviewRequestsNumber struct {
	TotalCount int
}

type ReviewRequests struct {
	TotalCount int
	Nodes      []ReviewRequestNode
}

func (r ReviewRequestNode) GetReviewerDisplayName() string {
	if r.RequestedReviewer.User.Login != "" {
		return r.RequestedReviewer.User.Login
	}
	if r.RequestedReviewer.Team.Slug != "" {
		return r.RequestedReviewer.Team.Slug
	}
	if r.RequestedReviewer.Bot.Login != "" {
		return r.RequestedReviewer.Bot.Login
	}
	if r.RequestedReviewer.Mannequin.Login != "" {
		return r.RequestedReviewer.Mannequin.Login
	}
	return ""
}

func (r ReviewRequestNode) GetReviewerType() string {
	if r.RequestedReviewer.User.Login != "" {
		return "User"
	}
	if r.RequestedReviewer.Team.Slug != "" {
		return "Team"
	}
	if r.RequestedReviewer.Bot.Login != "" {
		return "Bot"
	}
	if r.RequestedReviewer.Mannequin.Login != "" {
		return "Mannequin"
	}
	return ""
}

func (r ReviewRequestNode) IsTeam() bool {
	return r.RequestedReviewer.Team.Slug != ""
}

type PRLabel struct {
	Color string
	Name  string
}

type PRLabels struct {
	Nodes []Label
}

type MergeStateStatus string

type PageInfo struct {
	HasNextPage bool
	StartCursor string
	EndCursor   string
}

func (data PullRequestData) GetAuthor(theme theme.Theme, showAuthorIcon bool) string {
	author := data.Author.Login
	if showAuthorIcon {
		author += fmt.Sprintf(" %s", GetAuthorRoleIcon(data.AuthorAssociation, theme))
	}
	return author
}

func (data PullRequestData) GetTitle() string {
	return data.Title
}

func (data PullRequestData) GetRepoNameWithOwner() string {
	return data.Repository.NameWithOwner
}

func (data PullRequestData) GetRepoNameAndOwner() (owner, repoName string) {
	return data.Repository.Owner.Login, data.Repository.Name
}

func (data PullRequestData) GetNumber() int {
	return data.Number
}

func (data PullRequestData) GetUrl() string {
	return data.Url
}

func (data PullRequestData) GetUpdatedAt() time.Time {
	return data.UpdatedAt
}

func (data PullRequestData) GetCreatedAt() time.Time {
	return data.CreatedAt
}

// ToPullRequestData converts EnrichedPullRequestData to PullRequestData
// This is useful when we fetch a single PR and need basic PR fields
func (e EnrichedPullRequestData) ToPullRequestData() PullRequestData {
	return PullRequestData{
		Number:            e.Number,
		Title:             e.Title,
		Author:            e.Author,
		AuthorAssociation: e.AuthorAssociation,
		UpdatedAt:         e.UpdatedAt,
		CreatedAt:         e.CreatedAt,
		Url:               e.Url,
		State:             e.State,
		Mergeable:         e.Mergeable,
		ReviewDecision:    e.ReviewDecision,
		Additions:         e.Additions,
		Deletions:         e.Deletions,
		HeadRefName:       e.HeadRefName,
		BaseRefName:       e.BaseRefName,
		HeadRepository:    e.HeadRepository,
		HeadRef:           e.HeadRef,
		Repository:        e.Repository,
		Assignees:         e.Assignees,
		IsDraft:           e.IsDraft,
		Labels:            e.Labels,
		// The enriched data is shown instead of the list's status fields.
		StatusLoaded: true,
		// Note: Comments, ReviewThreads, Reviews, ReviewRequests, Commits
		// have different types in EnrichedPullRequestData vs PullRequestData
		// We leave them as zero values since the enriched data will be used instead
	}
}

func makePullRequestsQuery(query string, advancedSearch bool) string {
	return makeSearchQuery("is:pr archived:false", query, advancedSearch)
}

type PullRequestsResponse struct {
	Prs        []PullRequestData
	TotalCount int
	PageInfo   PageInfo
}

var (
	client       *gh.GraphQLClient
	cachedClient *gh.GraphQLClient
)

func SetClient(c *gh.GraphQLClient) {
	client = c
	cachedClient = c
}

// ClearEnrichmentCache clears the cached GraphQL client used for fetching
// enriched PR/Issue data. Call this when refreshing to ensure fresh data.
func ClearEnrichmentCache() {
	cachedClient = nil
}

// IsEnrichmentCacheCleared returns true if the enrichment cache is cleared.
// This is primarily for testing purposes.
func IsEnrichmentCacheCleared() bool {
	return cachedClient == nil
}

// ensureSearchClient creates the shared GraphQL client used for PR searches
// if it doesn't exist yet.
func ensureSearchClient() error {
	if client != nil {
		return nil
	}

	var err error
	if config.IsFeatureEnabled(config.FF_MOCK_DATA) {
		log.Info("using mock data", "server", "https://localhost:3000")
		http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
		client, err = gh.NewGraphQLClient(
			gh.ClientOptions{Host: "localhost:3000", AuthToken: "fake-token"},
		)
	} else {
		level := os.Getenv("LOG_LEVEL")
		opts := gh.ClientOptions{}
		if level == "debug" {
			logger := NewHTTPLogger(0)
			opts.Log = &logger
			opts.LogVerboseHTTP = true
			opts.LogColorize = true
		}
		client, err = gh.NewGraphQLClient(opts)
	}
	return err
}

// FetchPullRequests searches PRs and fetches each one's status too, which
// can take seconds per PR. To show a list quickly, use SearchPullRequests and
// FetchPullRequestStatuses instead.
func FetchPullRequests(
	query string,
	limit int,
	pageInfo *PageInfo,
	advancedSearch bool,
) (PullRequestsResponse, error) {
	res, err := SearchPullRequests(query, limit, pageInfo, advancedSearch)
	if err != nil || len(res.Prs) == 0 {
		return res, err
	}
	ids := make([]string, 0, len(res.Prs))
	for _, pr := range res.Prs {
		ids = append(ids, pr.Id)
	}
	statuses, err := FetchPullRequestStatuses(ids)
	if err != nil {
		return PullRequestsResponse{}, err
	}
	for i := range res.Prs {
		if status, ok := statuses[res.Prs[i].Id]; ok {
			res.Prs[i].ApplyStatus(status)
		}
	}
	return res, nil
}

// statusTimeout bounds one FetchPullRequestStatuses request. GitHub gives up
// on a query after about 10 seconds itself.
const statusTimeout = 30 * time.Second

// FetchPullRequestStatuses fetches the status fields of the PRs with the
// given node ids, by id.
func FetchPullRequestStatuses(ids []string) (map[string]PullRequestStatus, error) {
	if err := ensureSearchClient(); err != nil {
		return nil, err
	}

	var queryResult struct {
		Nodes []struct {
			PullRequest PullRequestStatus `graphql:"... on PullRequest"`
		} `graphql:"nodes(ids: $ids)"`
	}
	variables := map[string]any{
		"ids": ids,
	}
	log.Debug("Fetching PR statuses", "count", len(ids))
	ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
	defer cancel()
	err := client.QueryWithContext(ctx, "FetchPullRequestStatuses", &queryResult, variables)
	if err != nil {
		return nil, err
	}

	statuses := make(map[string]PullRequestStatus, len(queryResult.Nodes))
	for _, node := range queryResult.Nodes {
		if node.PullRequest.Id != "" {
			statuses[node.PullRequest.Id] = node.PullRequest
		}
	}
	return statuses, nil
}

// SearchPullRequests searches PRs, fetching only what GitHub returns quickly.
// The PRs' status fields are left out: see FetchPullRequestStatuses.
func SearchPullRequests(
	query string,
	limit int,
	pageInfo *PageInfo,
	advancedSearch bool,
) (PullRequestsResponse, error) {
	err := ensureSearchClient()
	if err != nil {
		return PullRequestsResponse{}, err
	}

	var queryResult struct {
		Search struct {
			Nodes []struct {
				PullRequest pullRequestListNode `graphql:"... on PullRequest"`
			}
			IssueCount int
			PageInfo   PageInfo
		} `graphql:"search(type: $searchType, first: $limit, after: $endCursor, query: $query)"`
	}
	var endCursor *string
	if pageInfo != nil {
		endCursor = &pageInfo.EndCursor
	}
	variables := map[string]any{
		"query":      graphql.String(makePullRequestsQuery(query, advancedSearch)),
		"searchType": getSearchType(advancedSearch),
		"limit":      graphql.Int(limit),
		"endCursor":  (*graphql.String)(endCursor),
	}
	log.Debug(
		"Fetching PRs",
		"query", query,
		"limit", limit,
		"endCursor", endCursor,
		"advancedSearch", advancedSearch,
	)
	err = client.Query("SearchPullRequests", &queryResult, variables)
	if err != nil {
		log.Error("failed fetching PRs", "err", err)
		return PullRequestsResponse{}, err
	}
	log.Info("Successfully fetched PRs", "count", queryResult.Search.IssueCount)

	prs := make([]PullRequestData, 0, len(queryResult.Search.Nodes))
	for _, node := range queryResult.Search.Nodes {
		prs = append(prs, node.PullRequest.toPullRequestData())
	}

	return PullRequestsResponse{
		Prs:        prs,
		TotalCount: queryResult.Search.IssueCount,
		PageInfo:   queryResult.Search.PageInfo,
	}, nil
}

func FetchPullRequest(prUrl string) (EnrichedPullRequestData, error) {
	var err error
	if client == nil {
		client, err = gh.DefaultGraphQLClient()
		if err != nil {
			return EnrichedPullRequestData{}, err
		}
	}

	var queryResult struct {
		Resource struct {
			PullRequest EnrichedPullRequestData `graphql:"... on PullRequest"`
		} `graphql:"resource(url: $url)"`
	}
	parsedUrl, err := url.Parse(prUrl)
	if err != nil {
		return EnrichedPullRequestData{}, err
	}
	variables := map[string]any{
		"url": githubv4.URI{URL: parsedUrl},
	}
	log.Debug("Fetching PR", "url", prUrl)
	err = client.Query("FetchEnrichedPullRequest", &queryResult, variables)
	if err != nil {
		return EnrichedPullRequestData{}, err
	}
	log.Info("Successfully fetched PR", "url", prUrl)

	return queryResult.Resource.PullRequest, nil
}
