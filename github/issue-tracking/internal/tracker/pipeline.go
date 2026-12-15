package tracker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const maxScannerBytes = 1024 * 1024

var placeholderRE = regexp.MustCompile(`<[^>]+>`)

// Tracker orchestrates the 5-step issue-tracking pipeline:
//  1. Classify from stream
//  2. Search configured repo for hit (100% fingerprint, fallback semantic)
//  3. Render issue from template + slots
//  4. File issue
//  5. Optionally decorate issue (project + fields)
type Tracker struct {
	cfg        Config
	classifier Classifier
	client     IssueClient
	renderer   *TemplateRenderer
}

// NewTracker validates required dependencies and constructs a Tracker.
func NewTracker(cfg Config, classifier Classifier, client IssueClient, renderer *TemplateRenderer) (*Tracker, error) {
	if classifier == nil {
		return nil, errors.New("tracker: classifier is required")
	}
	if client == nil {
		return nil, errors.New("tracker: issue client is required")
	}
	if renderer == nil {
		return nil, errors.New("tracker: template renderer is required")
	}
	return &Tracker{
		cfg:        cfg,
		classifier: classifier,
		client:     client,
		renderer:   renderer,
	}, nil
}

// ClassifyStream reads plain lines or JSONL from r and compacts them into Clusters.
func ClassifyStream(ctx context.Context, r io.Reader, classifier Classifier, jsonl bool, messageField string) ([]Cluster, error) {
	if classifier == nil {
		return nil, errors.New("tracker: classifier is required")
	}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), maxScannerBytes)

	var order []string
	byFP := map[string]*Cluster{}

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		item, err := parseStreamLine(line, jsonl, messageField)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(item.Message) == "" {
			continue
		}
		res, err := classifier.Classify(ctx, item.Message)
		if err != nil {
			return nil, fmt.Errorf("tracker: classify message: %w", err)
		}
		c, ok := byFP[res.Fingerprint]
		if !ok {
			c = &Cluster{
				Fingerprint: res.Fingerprint,
				Pattern:     res.Pattern,
				IsNovel:     res.IsNovel,
				Sample:      item,
			}
			byFP[res.Fingerprint] = c
			order = append(order, res.Fingerprint)
		}
		c.Count++
		c.Pattern = res.Pattern
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("tracker: scan stream: %w", err)
	}

	clusters := make([]Cluster, 0, len(order))
	for _, fp := range order {
		clusters = append(clusters, *byFP[fp])
	}
	return clusters, nil
}

func parseStreamLine(line string, jsonl bool, messageField string) (StreamItem, error) {
	if !jsonl {
		return StreamItem{Message: line}, nil
	}
	var item StreamItem
	if err := json.Unmarshal([]byte(line), &item); err != nil {
		return StreamItem{}, fmt.Errorf("tracker: parse jsonl line: %w", err)
	}
	if item.Message != "" && messageField == "" {
		return item, nil
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(line), &raw); err != nil {
		return item, nil
	}
	item.Message = extractMessage(raw, item.Message, messageField)
	return item, nil
}

func extractMessage(raw map[string]any, current, messageField string) string {
	if messageField != "" {
		if v, ok := raw[messageField].(string); ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	if strings.TrimSpace(current) != "" {
		return current
	}
	if v, ok := raw["error"].(string); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return current
}

// SearchCluster checks the configured repository for an exact fingerprint match
// (100% confidence) and optionally falls back to semantic search (<100%).
func (t *Tracker) SearchCluster(ctx context.Context, cluster Cluster) (SearchResult, error) {
	if strings.TrimSpace(t.cfg.Repo) == "" {
		return SearchResult{}, errors.New("tracker: repo is required for search")
	}

	if fpLabel := FingerprintLabel(t.cfg.LabelPrefix, cluster.Fingerprint); fpLabel != "" {
		hits, err := t.client.SearchByLabel(ctx, t.cfg.Repo, fpLabel)
		if err != nil {
			return SearchResult{}, fmt.Errorf("tracker: search by fingerprint label %q: %w", fpLabel, err)
		}
		if len(hits) > 0 {
			return SearchResult{
				Kind:       MatchFingerprint,
				Confidence: 1.0,
				Matches:    hits,
			}, nil
		}
	}

	if !t.cfg.SemanticSearch {
		return SearchResult{Kind: MatchNone}, nil
	}

	query := cleanSemanticQuery(firstNonEmpty(cluster.Pattern, cluster.Sample.Message))
	if query == "" {
		return SearchResult{Kind: MatchNone}, nil
	}
	hits, err := t.client.SearchSemantic(ctx, t.cfg.Repo, query, t.cfg.SemanticLimit)
	if err != nil {
		return SearchResult{}, fmt.Errorf("tracker: semantic search %q: %w", query, err)
	}
	if len(hits) > 0 {
		return SearchResult{
			Kind:       MatchSemantic,
			Confidence: 0.5,
			Matches:    hits,
		}, nil
	}
	return SearchResult{Kind: MatchNone}, nil
}

func cleanSemanticQuery(s string) string {
	cleaned := placeholderRE.ReplaceAllString(s, " ")
	return strings.Join(strings.Fields(cleaned), " ")
}

// DecorateIssue attaches issueURL to the configured project and applies field values.
func (t *Tracker) DecorateIssue(ctx context.Context, issueURL string) error {
	return DecorateProject(ctx, t.client, t.cfg.Project, issueURL)
}

// DecorateProject adds issueURL to project and sets every configured field value.
func DecorateProject(ctx context.Context, client IssueClient, project *ProjectConfig, issueURL string) error {
	if project == nil {
		return nil
	}
	if client == nil {
		return errors.New("tracker: issue client is required")
	}
	if strings.TrimSpace(project.Owner) == "" || project.Number <= 0 {
		return errors.New("tracker: project owner and positive project number are required")
	}
	if err := client.AddToProject(ctx, project.Owner, project.Number, issueURL); err != nil {
		return fmt.Errorf("tracker: add issue to project %s/%d: %w", project.Owner, project.Number, err)
	}
	for _, field := range project.Fields {
		if strings.TrimSpace(field.Name) == "" {
			continue
		}
		if err := client.EditProjectField(ctx, project.Owner, project.Number, issueURL, field); err != nil {
			return fmt.Errorf("tracker: set project field %q=%q: %w", field.Name, field.Value, err)
		}
	}
	return nil
}

// TrackClusters executes steps 2–5 for each compacted Cluster.
func (t *Tracker) TrackClusters(ctx context.Context, clusters []Cluster, slotOverrides map[string]string) ([]TrackOutcome, error) {
	outcomes := make([]TrackOutcome, 0, len(clusters))
	for _, cluster := range clusters {
		outcome, err := t.trackOne(ctx, cluster, slotOverrides)
		if err != nil {
			return outcomes, err
		}
		outcomes = append(outcomes, outcome)
	}
	return outcomes, nil
}

func (t *Tracker) trackOne(ctx context.Context, cluster Cluster, slotOverrides map[string]string) (TrackOutcome, error) {
	search, err := t.SearchCluster(ctx, cluster)
	if err != nil {
		return TrackOutcome{}, err
	}

	if search.Kind == MatchFingerprint {
		return t.handleExactHit(ctx, cluster, search)
	}

	slots := BuildSlots(cluster, t.cfg, slotOverrides)
	rendered, err := t.renderer.Render(slots)
	if err != nil {
		return TrackOutcome{}, err
	}

	if search.Kind == MatchSemantic {
		return TrackOutcome{
			Cluster:  cluster,
			Search:   search,
			Rendered: &rendered,
			Action:   ActionNeedsReview,
		}, nil
	}

	if t.cfg.DryRun {
		return TrackOutcome{
			Cluster:  cluster,
			Search:   search,
			Rendered: &rendered,
			Action:   ActionDryRun,
		}, nil
	}

	return t.fileAndDecorate(ctx, cluster, search, rendered)
}

func (t *Tracker) handleExactHit(ctx context.Context, cluster Cluster, search SearchResult) (TrackOutcome, error) {
	hit := search.Matches[0]
	outcome := TrackOutcome{
		Cluster:  cluster,
		Search:   search,
		Action:   ActionSkippedHit,
		IssueURL: hit.URL,
	}
	if !t.cfg.CommentOnHit || t.cfg.DryRun {
		return outcome, nil
	}
	comment := fmt.Sprintf(
		"Recurring failure observed (%d occurrence(s), fingerprint `%s`).\n\n```text\n%s\n```",
		cluster.Count, cluster.Fingerprint, cluster.Sample.Message,
	)
	if err := t.client.AddComment(ctx, t.cfg.Repo, hit.Number, comment); err != nil {
		return TrackOutcome{}, fmt.Errorf("tracker: comment on issue #%d: %w", hit.Number, err)
	}
	outcome.Action = ActionCommentedHit
	return outcome, nil
}

func (t *Tracker) fileAndDecorate(ctx context.Context, cluster Cluster, search SearchResult, rendered RenderedIssue) (TrackOutcome, error) {
	url, err := t.client.CreateIssue(ctx, t.cfg.Repo, rendered)
	if err != nil {
		return TrackOutcome{}, fmt.Errorf("tracker: create issue: %w", err)
	}
	outcome := TrackOutcome{
		Cluster:  cluster,
		Search:   search,
		Rendered: &rendered,
		Action:   ActionFiled,
		IssueURL: url,
	}
	if t.cfg.Project == nil {
		return outcome, nil
	}
	if err := t.DecorateIssue(ctx, url); err != nil {
		outcome.DecorateErr = err.Error()
		return outcome, nil
	}
	outcome.Decorated = true
	outcome.Action = ActionFiledAndDecor
	return outcome, nil
}
