package gh_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/gh"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

type fakeRunner struct {
	gotArgs  []string
	gotStdin string
	out      []byte
	err      error
}

func (f *fakeRunner) Run(_ context.Context, stdin string, args ...string) ([]byte, error) {
	f.gotStdin = stdin
	f.gotArgs = args
	return f.out, f.err
}

func TestClient_Commands(t *testing.T) {
	type testCase struct {
		name      string
		out       []byte
		invoke    func(c *gh.Client) error
		wantArgs  []string
		wantStdin string
	}

	testCases := []testCase{
		{
			name: "MUST search exact fingerprint label via gh issue list --state all",
			out:  []byte(`[{"number":42,"url":"https://github.com/o/r/issues/42","title":"t","state":"OPEN","labels":[{"name":"bug"}]}]`),
			invoke: func(c *gh.Client) error {
				got, err := c.SearchByLabel(t.Context(), "o/r", "dlq:fingerprint:1")
				require.NoError(t, err)
				require.Len(t, got, 1)
				require.Equal(t, 42, got[0].Number)
				require.Equal(t, []string{"bug"}, got[0].Labels)
				return nil
			},
			wantArgs: []string{"issue", "list", "--repo", "o/r", "--state", "all", "--label", "dlq:fingerprint:1", "--limit", "10", "--json", "number,url,title,state,labels"},
		},
		{
			name: "MUST search semantically via gh search issues --search-type semantic",
			out:  []byte(`[{"number":7,"url":"https://github.com/o/r/issues/7","title":"similar","state":"OPEN","labels":[]}]`),
			invoke: func(c *gh.Client) error {
				got, err := c.SearchSemantic(t.Context(), "o/r", "timeout talking to db", 3)
				require.NoError(t, err)
				require.Len(t, got, 1)
				require.Equal(t, 7, got[0].Number)
				return nil
			},
			wantArgs: []string{"search", "issues", "timeout talking to db", "--repo", "o/r", "--search-type", "semantic", "--limit", "3", "--json", "number,url,title,state,labels"},
		},
		{
			name: "MUST create issue via gh issue create with body over stdin",
			out:  []byte("https://github.com/o/r/issues/99\n"),
			invoke: func(c *gh.Client) error {
				url, err := c.CreateIssue(t.Context(), "o/r", tracker.RenderedIssue{
					Title:  "boom",
					Body:   "## Summary\nboom\n",
					Labels: []string{"bug", "fingerprint:1"},
				})
				require.NoError(t, err)
				require.Equal(t, "https://github.com/o/r/issues/99", url)
				return nil
			},
			wantArgs:  []string{"issue", "create", "--repo", "o/r", "--title", "boom", "--body-file", "-", "--label", "bug", "--label", "fingerprint:1"},
			wantStdin: "## Summary\nboom\n",
		},
		{
			name: "MUST add issue to project via gh project item-add",
			invoke: func(c *gh.Client) error {
				return c.AddToProject(t.Context(), "my-org", 12, "https://github.com/o/r/issues/99")
			},
			wantArgs: []string{"project", "item-add", "12", "--owner", "my-org", "--url", "https://github.com/o/r/issues/99"},
		},
		{
			name: "MUST edit project field via gh project item-edit --field --value",
			invoke: func(c *gh.Client) error {
				return c.EditProjectField(t.Context(), "my-org", 12, "https://github.com/o/r/issues/99", tracker.ProjectFieldConfig{
					Name:  "Status",
					Value: "Needs Grooming",
				})
			},
			wantArgs: []string{"project", "item-edit", "12", "--owner", "my-org", "--url", "https://github.com/o/r/issues/99", "--field", "Status", "--value", "Needs Grooming"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			fr := &fakeRunner{out: tc.out}
			client := gh.NewClient(fr)
			require.NoError(t, tc.invoke(client))
			require.Equal(t, tc.wantArgs, fr.gotArgs)
			require.Equal(t, tc.wantStdin, fr.gotStdin)
		})
	}
}
