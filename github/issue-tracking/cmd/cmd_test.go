package cmd_test

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/cmd"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

type stubClient struct {
	createdURL string
	added      int
	edited     []tracker.ProjectFieldConfig
}

func (s *stubClient) SearchByLabel(_ context.Context, _, _ string) ([]tracker.ExistingIssue, error) {
	return nil, nil
}

func (s *stubClient) SearchSemantic(_ context.Context, _, _ string, _ int) ([]tracker.ExistingIssue, error) {
	return nil, nil
}

func (s *stubClient) CreateIssue(_ context.Context, _ string, _ tracker.RenderedIssue) (string, error) {
	return s.createdURL, nil
}

func (s *stubClient) AddComment(_ context.Context, _ string, _ int, _ string) error {
	return nil
}

func (s *stubClient) AddToProject(_ context.Context, _ string, _ int, _ string) error {
	s.added++
	return nil
}

func (s *stubClient) EditProjectField(_ context.Context, _ string, _ int, _ string, field tracker.ProjectFieldConfig) error {
	s.edited = append(s.edited, field)
	return nil
}

func TestCLI_EndToEnd(t *testing.T) {
	type testCase struct {
		name      string
		args      []string
		stdin     string
		assertOut func(t *testing.T, out string, sc *stubClient)
	}

	testCases := []testCase{
		{
			name:  "MUST classify plain stream into compacted JSONL clusters",
			args:  []string{"classify"},
			stdin: "error loading 11111111-1111-1111-1111-111111111111\nerror loading 22222222-2222-2222-2222-222222222222\n",
			assertOut: func(t *testing.T, out string, _ *stubClient) {
				lines := strings.Split(strings.TrimSpace(out), "\n")
				require.Len(t, lines, 1)
				var c tracker.Cluster
				require.NoError(t, json.Unmarshal([]byte(lines[0]), &c))
				require.Equal(t, 2, c.Count)
				require.Contains(t, c.Pattern, "<UUID>")
			},
		},
		{
			name:  "MUST run track --dry-run end-to-end without calling CreateIssue",
			args:  []string{"track", "--repo", "owner/repo", "--label-prefix", "dlq", "--label", "bug", "--dry-run"},
			stdin: "timeout talking to db 42\n",
			assertOut: func(t *testing.T, out string, _ *stubClient) {
				var outcome tracker.TrackOutcome
				require.NoError(t, json.Unmarshal([]byte(strings.TrimSpace(out)), &outcome))
				require.Equal(t, tracker.ActionDryRun, outcome.Action)
				require.NotNil(t, outcome.Rendered)
				require.Contains(t, outcome.Rendered.Labels, "bug")
			},
		},
		{
			name: "MUST decorate an existing issue with ordered project fields",
			args: []string{
				"decorate",
				"--url", "https://github.com/owner/repo/issues/1",
				"--project-owner", "my-org",
				"--project-number", "7",
				"--field", "Status=Needs Grooming",
				"--field", "Priority=P2",
			},
			assertOut: func(t *testing.T, out string, sc *stubClient) {
				require.Contains(t, out, "decorated https://github.com/owner/repo/issues/1")
				require.Equal(t, 1, sc.added)
				require.Equal(t, []tracker.ProjectFieldConfig{
					{Name: "Status", Value: "Needs Grooming"},
					{Name: "Priority", Value: "P2"},
				}, sc.edited)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			sc := &stubClient{createdURL: "https://github.com/owner/repo/issues/99"}
			root := cmd.NewRootCmd(cmd.Dependencies{Client: sc})
			var stdout bytes.Buffer
			root.SetOut(&stdout)
			root.SetErr(&stdout)
			root.SetIn(strings.NewReader(tc.stdin))
			root.SetArgs(tc.args)

			require.NoError(t, root.ExecuteContext(t.Context()))
			tc.assertOut(t, stdout.String(), sc)
		})
	}
}
