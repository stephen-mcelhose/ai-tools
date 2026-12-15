package drain_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/drain"
)

func TestClassifier_ClassifyAndPersist(t *testing.T) {
	type testCase struct {
		name              string
		messages          []string
		wantUniqueCluster int
		wantLastNovel     bool
		wantPatternSubstr string
	}

	testCases := []testCase{
		{
			name: "MUST collapse messages differing only by UUID into one cluster",
			messages: []string{
				"failed to load record 11111111-1111-1111-1111-111111111111 from spanner",
				"failed to load record 22222222-2222-2222-2222-222222222222 from spanner",
			},
			wantUniqueCluster: 1,
			wantLastNovel:     false,
			wantPatternSubstr: "<UUID>",
		},
		{
			name: "MUST separate structurally distinct errors into distinct fingerprints",
			messages: []string{
				"connection refused to upstream db",
				"invalid field mask path observations.value",
			},
			wantUniqueCluster: 2,
			wantLastNovel:     true,
			wantPatternSubstr: "invalid field mask",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			clf, err := drain.New(drain.DefaultConfig())
			require.NoError(t, err)

			seen := map[string]struct{}{}
			var lastNovel bool
			var lastPattern string
			for _, msg := range tc.messages {
				res, err := clf.Classify(t.Context(), msg)
				require.NoError(t, err)
				require.NotEmpty(t, res.Fingerprint)
				seen[res.Fingerprint] = struct{}{}
				lastNovel = res.IsNovel
				lastPattern = res.Pattern
			}

			require.Len(t, seen, tc.wantUniqueCluster)
			require.Equal(t, tc.wantLastNovel, lastNovel)
			require.Contains(t, lastPattern, tc.wantPatternSubstr)

			// Verify state persistence preserves fingerprint stability.
			var buf bytes.Buffer
			require.NoError(t, clf.Save(&buf))

			reloaded, err := drain.Load(&buf)
			require.NoError(t, err)

			resAfter, err := reloaded.Classify(t.Context(), tc.messages[0])
			require.NoError(t, err)
			require.False(t, resAfter.IsNovel)
			_, existed := seen[resAfter.Fingerprint]
			require.True(t, existed)
		})
	}
}

func TestLoad_InvalidState(t *testing.T) {
	_, err := drain.Load(strings.NewReader("not-json"))
	require.Error(t, err)
}
