package data

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	gh "github.com/cli/go-gh/v2/pkg/api"
	"github.com/stretchr/testify/require"
)

func TestMakeSearchQuery(t *testing.T) {
	tests := []struct {
		name           string
		filters        string
		advancedSearch bool
		wantPrs        string
		wantIssues     string
	}{
		{
			name:       "classic search leaves filters untouched",
			filters:    "author:@me OR assignee:@me",
			wantPrs:    "is:pr archived:false author:@me OR assignee:@me sort:updated",
			wantIssues: "is:issue archived:false author:@me OR assignee:@me sort:updated",
		},
		{
			name:           "advanced search groups filters",
			filters:        "author:@me OR assignee:@me",
			advancedSearch: true,
			wantPrs:        "is:pr archived:false (author:@me OR assignee:@me) sort:updated",
			wantIssues:     "is:issue archived:false (author:@me OR assignee:@me) sort:updated",
		},
		{
			name:           "advanced search keeps nested groups",
			filters:        "org:cli (label:bug OR label:enhancement)",
			advancedSearch: true,
			wantPrs:        "is:pr archived:false (org:cli (label:bug OR label:enhancement)) sort:updated",
			wantIssues:     "is:issue archived:false (org:cli (label:bug OR label:enhancement)) sort:updated",
		},
		{
			name:           "advanced search doesn't add empty parentheses",
			filters:        "  ",
			advancedSearch: true,
			wantPrs:        "is:pr archived:false    sort:updated",
			wantIssues:     "is:issue archived:false    sort:updated",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.wantPrs, makePullRequestsQuery(tt.filters, tt.advancedSearch))
			require.Equal(t, tt.wantIssues, makeIssuesQuery(tt.filters, tt.advancedSearch))
		})
	}
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type recordingTransport struct {
	requests []graphQLRequest
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	var gqlReq graphQLRequest
	if err := json.Unmarshal(body, &gqlReq); err != nil {
		return nil, err
	}
	rt.requests = append(rt.requests, gqlReq)

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body: io.NopCloser(strings.NewReader(
			`{"data":{"search":{"nodes":[],"issueCount":0,"pageInfo":{}}}}`,
		)),
		Request: req,
	}, nil
}

func TestSearchRequestsUseSearchType(t *testing.T) {
	originalClient := client
	originalCachedClient := cachedClient
	defer func() {
		client = originalClient
		cachedClient = originalCachedClient
	}()

	fetchers := map[string]func(advancedSearch bool) error{
		"prs": func(advancedSearch bool) error {
			_, err := FetchPullRequests("author:@me OR assignee:@me", 5, nil, advancedSearch)
			return err
		},
		"issues": func(advancedSearch bool) error {
			_, err := FetchIssues("author:@me OR assignee:@me", 5, nil, advancedSearch)
			return err
		},
	}

	for name, fetch := range fetchers {
		for _, advancedSearch := range []bool{false, true} {
			rt := &recordingTransport{}
			c, err := gh.NewGraphQLClient(gh.ClientOptions{
				Host:      "github.com",
				AuthToken: "fake-token",
				Transport: rt,
			})
			require.NoError(t, err)
			SetClient(c)

			require.NoError(t, fetch(advancedSearch), name)
			require.Len(t, rt.requests, 1, name)

			req := rt.requests[0]
			require.Contains(t, req.Query, "$searchType:SearchType!", name)
			require.Contains(t, req.Query, "search(type: $searchType", name)

			wantType, wantQuery := "ISSUE", "author:@me OR assignee:@me sort:updated"
			if advancedSearch {
				wantType, wantQuery = "ISSUE_ADVANCED", "(author:@me OR assignee:@me) sort:updated"
			}
			require.Equal(t, wantType, req.Variables["searchType"], name)
			require.Contains(t, req.Variables["query"], wantQuery, name)
		}
	}
}
