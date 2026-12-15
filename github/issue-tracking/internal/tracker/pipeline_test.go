package tracker_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/drain"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

type fakeIssueClient struct {
	labelHits    []tracker.ExistingIssue
	semanticHits []tracker.ExistingIssue
	createdURL   string
	decorateErr  error

	createdIssues []tracker.RenderedIssue
	comments      []string
	addedProjects []int
	editedFields  []tracker.ProjectFieldConfig
}

func (f *fakeIssueClient) SearchByLabel(_ context.Context, _, _ string) ([]tracker.ExistingIssue, error) {
	return f.labelHits, nil
}

func (f *fakeIssueClient) SearchSemantic(_ context.Context, _, _ string, _ int) ([]tracker.ExistingIssue, error) {
	return f.semanticHits, nil
}

func (f *fakeIssueClient) CreateIssue(_ context.Context, _ string, issue tracker.RenderedIssue) (string, error) {
	f.createdIssues = append(f.createdIssues, issue)
	return f.createdURL, nil
}

func (f *fakeIssueClient) AddComment(_ context.Context, _ string, _ int, body string) error {
	f.comments = append(f.comments, body)
	return nil
}

func (f *fakeIssueClient) AddToProject(_ context.Context, _ string, projectNumber int, _ string) error {
	if f.decorateErr != nil {
		return f.decorateErr
	}
	f.addedProjects = append(f.addedProjects, projectNumber)
	return nil
}

func (f *fakeIssueClient) EditProjectField(_ context.Context, _ string, _ int, _ string, field tracker.ProjectFieldConfig) error {
	f.editedFields = append(f.editedFields, field)
	return nil
}

func TestClassifyStream(t *testing.T) {
	type testCase struct {
		name         string
		input        string
		jsonl        bool
		messageField string
		wantClusters int
		wantCount0   int
	}

	testCases := []testCase{
		{
			name: "MUST compact plain-text stream into deduplicated clusters",
			input: strings.Join([]string{
				"failed to fetch 11111111-1111-1111-1111-111111111111",
				"",
				"failed to fetch 22222222-2222-2222-2222-222222222222",
				"permission denied on bucket foo",
			}, "\n"),
			jsonl:        false,
			wantClusters: 2,
			wantCount0:   2,
		},
		{
			name: "MUST read JSONL stream with custom error field",
			input: strings.Join([]string{
				`{"error":"timeout calling upstream 10","source":"api"}`,
				`{"error":"timeout calling upstream 20","source":"api"}`,
			}, "\n"),
			jsonl:        true,
			messageField: "error",
			wantClusters: 1,
			wantCount0:   2,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clf, err := drain.New(drain.DefaultConfig())
			require.NoError(t, err)

			clusters, err := tracker.ClassifyStream(t.Context(), strings.NewReader(tc.input), clf, tc.jsonl, tc.messageField)
			require.NoError(t, err)
			require.Len(t, clusters, tc.wantClusters)
			require.Equal(t, tc.wantCount0, clusters[0].Count)
		})
	}
}

func TestTracker_TrackClusters(t *testing.T) {
	type testCase struct {
		name           string
		cfg            tracker.Config
		client         *fakeIssueClient
		wantAction     tracker.ActionTaken
		wantMatchKind  tracker.MatchKind
		wantCreated    int
		wantComments   int
		wantDecorated  bool
		wantDecorError bool
	}

	baseCluster := tracker.Cluster{
		Fingerprint: "1",
		Pattern:     "failed to fetch <UUID>",
		Count:       5,
		IsNovel:     true,
		Sample:      tracker.StreamItem{Message: "failed to fetch 11111111-1111-1111-1111-111111111111"},
	}

	testCases := []testCase{
		{
			name: "MUST skip filing on 100% fingerprint match when comment_on_hit is false",
			cfg:  tracker.Config{Repo: "o/r", LabelPrefix: "dlq"},
			client: &fakeIssueClient{
				labelHits: []tracker.ExistingIssue{{Number: 10, URL: "https://github.com/o/r/issues/10"}},
			},
			wantAction:    tracker.ActionSkippedHit,
			wantMatchKind: tracker.MatchFingerprint,
		},
		{
			name: "MUST comment on 100% fingerprint match when comment_on_hit is true",
			cfg:  tracker.Config{Repo: "o/r", LabelPrefix: "dlq", CommentOnHit: true},
			client: &fakeIssueClient{
				labelHits: []tracker.ExistingIssue{{Number: 10, URL: "https://github.com/o/r/issues/10"}},
			},
			wantAction:    tracker.ActionCommentedHit,
			wantMatchKind: tracker.MatchFingerprint,
			wantComments:  1,
		},
		{
			name: "MUST flag semantic candidate for review instead of auto-filing",
			cfg:  tracker.Config{Repo: "o/r", SemanticSearch: true},
			client: &fakeIssueClient{
				semanticHits: []tracker.ExistingIssue{{Number: 7, URL: "https://github.com/o/r/issues/7"}},
			},
			wantAction:    tracker.ActionNeedsReview,
			wantMatchKind: tracker.MatchSemantic,
		},
		{
			name:          "MUST preview rendered issue without filing on dry-run",
			cfg:           tracker.Config{Repo: "o/r", DryRun: true},
			client:        &fakeIssueClient{},
			wantAction:    tracker.ActionDryRun,
			wantMatchKind: tracker.MatchNone,
		},
		{
			name: "MUST file and decorate issue when project config is present",
			cfg: tracker.Config{
				Repo: "o/r",
				Project: &tracker.ProjectConfig{
					Owner:  "my-org",
					Number: 4,
					Fields: []tracker.ProjectFieldConfig{{Name: "Status", Value: "Needs Grooming"}},
				},
			},
			client:        &fakeIssueClient{createdURL: "https://github.com/o/r/issues/99"},
			wantAction:    tracker.ActionFiledAndDecor,
			wantMatchKind: tracker.MatchNone,
			wantCreated:   1,
			wantDecorated: true,
		},
		{
			name: "MUST preserve filed URL if project decoration fails",
			cfg: tracker.Config{
				Repo:    "o/r",
				Project: &tracker.ProjectConfig{Owner: "my-org", Number: 4},
			},
			client: &fakeIssueClient{
				createdURL:  "https://github.com/o/r/issues/100",
				decorateErr: errors.New("missing project scope"),
			},
			wantAction:     tracker.ActionFiled,
			wantMatchKind:  tracker.MatchNone,
			wantCreated:    1,
			wantDecorError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clf, err := drain.New(drain.DefaultConfig())
			require.NoError(t, err)
			renderer, err := tracker.NewTemplateRenderer("[ERR]", tc.cfg.LabelPrefix, []string{"bug"}, "")
			require.NoError(t, err)
			trk, err := tracker.NewTracker(tc.cfg, clf, tc.client, renderer)
			require.NoError(t, err)

			outcomes, err := trk.TrackClusters(t.Context(), []tracker.Cluster{baseCluster}, nil)
			require.NoError(t, err)
			require.Len(t, outcomes, 1)

			got := outcomes[0]
			require.Equal(t, tc.wantAction, got.Action)
			require.Equal(t, tc.wantMatchKind, got.Search.Kind)
			require.Len(t, tc.client.createdIssues, tc.wantCreated)
			require.Len(t, tc.client.comments, tc.wantComments)
			require.Equal(t, tc.wantDecorated, got.Decorated)
			if tc.wantDecorError {
				require.NotEmpty(t, got.DecorateErr)
				require.NotEmpty(t, got.IssueURL)
			}
		})
	}
}
