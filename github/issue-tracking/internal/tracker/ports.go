package tracker

import "context"

// Classifier compacts raw error messages into stable fingerprinted patterns.
type Classifier interface {
	Classify(ctx context.Context, message string) (ClassificationResult, error)
}

// IssueClient is the consumer-side port for GitHub issue search, filing, and project decoration.
type IssueClient interface {
	// SearchByLabel returns issues carrying the exact fingerprint label (100% match).
	SearchByLabel(ctx context.Context, repo, label string) ([]ExistingIssue, error)
	// SearchSemantic returns candidate issues ranked by semantic similarity (<100% match).
	SearchSemantic(ctx context.Context, repo, query string, limit int) ([]ExistingIssue, error)
	// CreateIssue files a new issue and returns its URL.
	CreateIssue(ctx context.Context, repo string, issue RenderedIssue) (string, error)
	// AddComment posts a comment on an existing issue number.
	AddComment(ctx context.Context, repo string, number int, body string) error
	// AddToProject attaches an issue URL to a GitHub Project v2.
	AddToProject(ctx context.Context, owner string, projectNumber int, issueURL string) error
	// EditProjectField sets a field value on a project item identified by issue URL.
	EditProjectField(ctx context.Context, owner string, projectNumber int, issueURL string, field ProjectFieldConfig) error
}
