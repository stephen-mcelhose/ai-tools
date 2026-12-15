package gh

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

// Runner executes a gh CLI invocation with optional stdin and returns stdout bytes.
type Runner interface {
	Run(ctx context.Context, stdin string, args ...string) ([]byte, error)
}

// ExecRunner invokes the local gh binary via os/exec.
type ExecRunner struct {
	Binary string
}

// Run executes gh with args and optional stdin, returning stdout or an error containing stderr.
func (r ExecRunner) Run(ctx context.Context, stdin string, args ...string) ([]byte, error) {
	bin := r.Binary
	if bin == "" {
		bin = "gh"
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return nil, fmt.Errorf("gh %s: %w: %s", strings.Join(args, " "), err, msg)
		}
		return nil, fmt.Errorf("gh %s: %w", strings.Join(args, " "), err)
	}
	return stdout.Bytes(), nil
}

// Client implements tracker.IssueClient by invoking the gh CLI.
type Client struct {
	runner Runner
}

// NewClient constructs a gh CLI IssueClient. When runner is nil, ExecRunner is used.
func NewClient(runner Runner) *Client {
	if runner == nil {
		runner = ExecRunner{}
	}
	return &Client{runner: runner}
}

type ghIssueJSON struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	State  string `json:"state"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

func decodeIssues(data []byte) ([]tracker.ExistingIssue, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}
	var raw []ghIssueJSON
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return nil, fmt.Errorf("gh: decode issues json: %w", err)
	}
	out := make([]tracker.ExistingIssue, 0, len(raw))
	for _, item := range raw {
		labels := make([]string, 0, len(item.Labels))
		for _, l := range item.Labels {
			labels = append(labels, l.Name)
		}
		out = append(out, tracker.ExistingIssue{
			Number: item.Number,
			URL:    item.URL,
			Title:  item.Title,
			State:  item.State,
			Labels: labels,
		})
	}
	return out, nil
}

// SearchByLabel queries REST issues by exact label via `gh issue list --state all`.
func (c *Client) SearchByLabel(ctx context.Context, repo, label string) ([]tracker.ExistingIssue, error) {
	out, err := c.runner.Run(ctx, "",
		"issue", "list",
		"--repo", repo,
		"--state", "all",
		"--label", label,
		"--limit", "10",
		"--json", "number,url,title,state,labels",
	)
	if err != nil {
		return nil, err
	}
	return decodeIssues(out)
}

// SearchSemantic queries GitHub's semantic issue search via `gh search issues --search-type semantic`.
func (c *Client) SearchSemantic(ctx context.Context, repo, query string, limit int) ([]tracker.ExistingIssue, error) {
	if limit <= 0 {
		limit = 5
	}
	out, err := c.runner.Run(ctx, "",
		"search", "issues",
		query,
		"--repo", repo,
		"--search-type", "semantic",
		"--limit", strconv.Itoa(limit),
		"--json", "number,url,title,state,labels",
	)
	if err != nil {
		return nil, err
	}
	return decodeIssues(out)
}

// CreateIssue creates a new issue via `gh issue create --body-file -` and returns its URL.
func (c *Client) CreateIssue(ctx context.Context, repo string, issue tracker.RenderedIssue) (string, error) {
	args := []string{
		"issue", "create",
		"--repo", repo,
		"--title", issue.Title,
		"--body-file", "-",
	}
	for _, label := range issue.Labels {
		args = append(args, "--label", label)
	}
	out, err := c.runner.Run(ctx, issue.Body, args...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// AddComment posts a comment on an existing issue via `gh issue comment --body-file -`.
func (c *Client) AddComment(ctx context.Context, repo string, number int, body string) error {
	_, err := c.runner.Run(ctx, body,
		"issue", "comment",
		strconv.Itoa(number),
		"--repo", repo,
		"--body-file", "-",
	)
	return err
}

// AddToProject attaches an issue URL to a GitHub Project v2 via `gh project item-add`.
func (c *Client) AddToProject(ctx context.Context, owner string, projectNumber int, issueURL string) error {
	_, err := c.runner.Run(ctx, "",
		"project", "item-add",
		strconv.Itoa(projectNumber),
		"--owner", owner,
		"--url", issueURL,
	)
	return err
}

// EditProjectField sets a named field value on a Project v2 item via `gh project item-edit`.
func (c *Client) EditProjectField(ctx context.Context, owner string, projectNumber int, issueURL string, field tracker.ProjectFieldConfig) error {
	_, err := c.runner.Run(ctx, "",
		"project", "item-edit",
		strconv.Itoa(projectNumber),
		"--owner", owner,
		"--url", issueURL,
		"--field", field.Name,
		"--value", field.Value,
	)
	return err
}
