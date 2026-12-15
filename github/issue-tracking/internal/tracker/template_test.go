package tracker_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func TestFingerprintLabel(t *testing.T) {
	type testCase struct {
		name        string
		prefix      string
		fingerprint string
		want        string
	}

	testCases := []testCase{
		{
			name:        "empty fingerprint returns empty label",
			prefix:      "dlq",
			fingerprint: "",
			want:        "",
		},
		{
			name:        "empty prefix formats bare fingerprint label",
			prefix:      "",
			fingerprint: "42",
			want:        "fingerprint:42",
		},
		{
			name:        "prefix and fingerprint join cleanly",
			prefix:      "obs-v2:dlq",
			fingerprint: "7",
			want:        "obs-v2:dlq:fingerprint:7",
		},
		{
			name:        "MUST enforce GitHub 50-char label cap",
			prefix:      strings.Repeat("a", 45),
			fingerprint: "1234",
			want:        strings.Repeat("a", 33) + ":fingerprint:1234",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tracker.FingerprintLabel(tc.prefix, tc.fingerprint)
			require.Equal(t, tc.want, got)
			require.LessOrEqual(t, len(got), tracker.MaxLabelChars)
		})
	}
}

func TestTemplateRenderer_Render(t *testing.T) {
	type testCase struct {
		name         string
		customTmpl   string
		slots        tracker.Slots
		wantTitle    string
		wantContains []string
		wantAbsent   []string
		wantLabels   []string
	}

	testCases := []testCase{
		{
			name: "MUST render default template with well-known slots and omit empty sections",
			slots: tracker.Slots{
				Summary:     "failed to load <UUID>",
				Fingerprint: "3",
				Pattern:     "failed to load <UUID>",
				Source:      "worker",
				Environment: "prod",
				Actual:      "failed to load 11111111-1111-1111-1111-111111111111",
				Count:       12,
			},
			wantTitle: "[ERR] worker: failed to load <UUID>",
			wantContains: []string{
				"## Summary",
				"**Source:** `worker`",
				"**Environment:** `prod`",
				"**Fingerprint:** `3`",
				"**Occurrences:** 12",
				"## Actual Behavior",
			},
			wantAbsent: []string{
				"## Steps to Reproduce",
				"## Expected Behavior",
				"## Additional Notes",
			},
			wantLabels: []string{"bug", "err:fingerprint:3"},
		},
		{
			name:       "MUST support custom Go text/template with code helper",
			customTmpl: "Pattern: {{code .Pattern}} | Repro: {{.Repro}} | Owner: {{index .Extra \"team\"}}",
			slots: tracker.Slots{
				Fingerprint: "9",
				Pattern:     "timeout talking to <*>",
				Repro:       "curl -s https://example.com",
				Extra:       map[string]string{"team": "platform"},
			},
			wantTitle: "[ERR] timeout talking to <*>",
			wantContains: []string{
				"Pattern: `timeout talking to <*>`",
				"Repro: curl -s https://example.com",
				"Owner: platform",
			},
			wantLabels: []string{"bug", "err:fingerprint:9"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r, err := tracker.NewTemplateRenderer("[ERR]", "err", []string{"bug"}, tc.customTmpl)
			require.NoError(t, err)

			got, err := r.Render(tc.slots)
			require.NoError(t, err)
			require.Equal(t, tc.wantTitle, got.Title)
			require.Equal(t, tc.wantLabels, got.Labels)
			for _, sub := range tc.wantContains {
				require.Contains(t, got.Body, sub)
			}
			for _, sub := range tc.wantAbsent {
				require.NotContains(t, got.Body, sub)
			}
		})
	}
}
