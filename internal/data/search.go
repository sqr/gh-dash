package data

import (
	"fmt"
	"strings"
)

// SearchType mirrors GitHub's GraphQL SearchType enum. The type name must stay
// "SearchType" because the GraphQL client derives the variable's type from it.
type SearchType string

const (
	// SearchTypeIssue is GitHub's classic issue and PR search.
	SearchTypeIssue SearchType = "ISSUE"
	// SearchTypeIssueAdvanced is GitHub's advanced issue and PR search, which
	// understands AND, OR and parentheses.
	SearchTypeIssueAdvanced SearchType = "ISSUE_ADVANCED"
)

func getSearchType(advancedSearch bool) SearchType {
	if advancedSearch {
		return SearchTypeIssueAdvanced
	}
	return SearchTypeIssue
}

// makeSearchQuery surrounds the user's filters with the qualifiers the
// dashboard always applies. With advanced search the filters are grouped in
// parentheses so a top-level OR can't drop the surrounding qualifiers, e.g.
// "author:@me OR assignee:@me" would otherwise also match issues and archived
// repos in a PR section.
func makeSearchQuery(prefix, filters string, advancedSearch bool) string {
	if advancedSearch && strings.TrimSpace(filters) != "" {
		filters = "(" + filters + ")"
	}
	return fmt.Sprintf("%s %s sort:updated", prefix, filters)
}
