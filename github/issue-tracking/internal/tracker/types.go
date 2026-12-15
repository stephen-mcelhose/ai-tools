package tracker

// StreamItem is a single error record read from a line or JSONL stream.
type StreamItem struct {
	Message     string            `json:"message"`
	Source      string            `json:"source,omitempty"`
	Environment string            `json:"environment,omitempty"`
	Repro       string            `json:"repro,omitempty"`
	Expected    string            `json:"expected,omitempty"`
	Actual      string            `json:"actual,omitempty"`
	Notes       string            `json:"notes,omitempty"`
	Extra       map[string]string `json:"extra,omitempty"`
}

// ClassificationResult is returned by a Classifier for a single message.
type ClassificationResult struct {
	Fingerprint string `json:"fingerprint"`
	Pattern     string `json:"pattern"`
	IsNovel     bool   `json:"is_novel"`
}

// Cluster is a compacted group of stream items sharing a fingerprint.
type Cluster struct {
	Fingerprint string     `json:"fingerprint"`
	Pattern     string     `json:"pattern"`
	Count       int        `json:"count"`
	IsNovel     bool       `json:"is_novel"`
	Sample      StreamItem `json:"sample"`
}

// MatchKind describes how strongly a repository issue matched a cluster.
type MatchKind string

const (
	MatchNone        MatchKind = "none"
	MatchFingerprint MatchKind = "fingerprint" // 100% exact label match
	MatchSemantic    MatchKind = "semantic"    // <100% semantic candidate match
)

// ExistingIssue represents an issue returned from GitHub search or list.
type ExistingIssue struct {
	Number int      `json:"number"`
	URL    string   `json:"url"`
	Title  string   `json:"title"`
	State  string   `json:"state"`
	Labels []string `json:"labels,omitempty"`
}

// SearchResult reports exact or semantic matches found in the configured repository.
type SearchResult struct {
	Kind       MatchKind       `json:"kind"`
	Confidence float64         `json:"confidence"`
	Matches    []ExistingIssue `json:"matches,omitempty"`
}

// RenderedIssue is a fully rendered issue ready for filing via gh.
type RenderedIssue struct {
	Title  string   `json:"title"`
	Body   string   `json:"body"`
	Labels []string `json:"labels"`
}

// ActionTaken records what the 5-step pipeline did for a cluster.
type ActionTaken string

const (
	ActionDryRun        ActionTaken = "dry_run"
	ActionSkippedHit    ActionTaken = "skipped_existing"
	ActionCommentedHit  ActionTaken = "commented_existing"
	ActionNeedsReview   ActionTaken = "semantic_candidate"
	ActionFiled         ActionTaken = "filed"
	ActionFiledAndDecor ActionTaken = "filed_and_decorated"
)

// TrackOutcome is the structured result for one cluster through the 5-step pipeline.
type TrackOutcome struct {
	Cluster     Cluster        `json:"cluster"`
	Search      SearchResult   `json:"search"`
	Rendered    *RenderedIssue `json:"rendered,omitempty"`
	Action      ActionTaken    `json:"action"`
	IssueURL    string         `json:"issue_url,omitempty"`
	Decorated   bool           `json:"decorated,omitempty"`
	DecorateErr string         `json:"decorate_error,omitempty"`
}
