// Outputs: /schema.json
export function GET() {
  return new Response(
    JSON.stringify({
      $schema: "https://json-schema.org/draft/2020-12/schema",
      $id: "pr-section.schema.json",
      title: "PR Section Options",
      description: "Defines a section in the dashboard's PRs view.",
      type: "object",
      required: ["title", "filters"],
      properties: {
        title: {
          title: "PR Title",
          description:
            "Defines the section's name as displayed in the tabs for the PRs view.",
          type: "string",
        },
        filters: {
          title: "PR Filters",
          description:
            "Defines the GitHub search filters for the PRs in the section's table.",
          type: "string",
        },
        layout: {
          $ref: "./layout/pr.json",
        },
        limit: {
          title: "PR Fetch Limit",
          type: "integer",
          minimum: 1,
        },
        advancedSearch: {
          title: "PR Advanced Search",
          description:
            "Use GitHub's advanced search, which supports AND, OR and parentheses in filters. Overrides defaults.advancedSearch.",
          type: "boolean",
        },
        watch: {
          title: "Watch for New PRs",
          description:
            "Check the section for new PRs in the background and report a blocked status to the terminal when one shows up. Overrides defaults.watch.",
          type: "boolean",
        },
        watchRequireGreenCi: {
          title: "Watch Only Green PRs",
          description:
            "Only report a new PR once the checks on its latest commit have passed. Overrides defaults.watchRequireGreenCi.",
          type: "boolean",
        },
        hideApproved: {
          title: "Hide Approved PRs",
          description:
            "Leave out the PRs you've approved, unless your review is requested again. Overrides defaults.hideApproved.",
          type: "boolean",
        },
      },
    }),
  );
}
