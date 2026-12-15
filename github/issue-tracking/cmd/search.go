package cmd

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/drain"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func newSearchCmd(deps Dependencies) *cobra.Command {
	var (
		repo          string
		labelPrefix   string
		fingerprint   string
		pattern       string
		semantic      bool
		semanticLimit int
	)

	cmd := &cobra.Command{
		Use:   "search",
		Short: "Step 2: Search a repo for an exact fingerprint match (100%) or semantic candidates",
		Long: `Queries GitHub for existing issues matching a Drain fingerprint label
via REST (gh issue list --state all). When no exact match exists and --semantic
is enabled, falls back to gh search issues --search-type semantic.`,
		Example: `  issue-tracking search --repo owner/repo --label-prefix dlq --fingerprint 12 --pattern "timeout calling <*>" --semantic`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			clf, err := drain.New(drain.DefaultConfig())
			if err != nil {
				return err
			}
			renderer, err := tracker.NewTemplateRenderer("", labelPrefix, nil, "")
			if err != nil {
				return err
			}
			trk, err := tracker.NewTracker(tracker.Config{
				Repo:           repo,
				LabelPrefix:    labelPrefix,
				SemanticSearch: semantic,
				SemanticLimit:  semanticLimit,
			}, clf, deps.Client, renderer)
			if err != nil {
				return err
			}
			res, err := trk.SearchCluster(cmd.Context(), tracker.Cluster{
				Fingerprint: fingerprint,
				Pattern:     pattern,
			})
			if err != nil {
				return err
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(res)
		},
	}

	cmd.Flags().StringVarP(&repo, "repo", "R", "", "Target GitHub repository in owner/repo format (required)")
	cmd.Flags().StringVar(&labelPrefix, "label-prefix", "", "Prefix for deterministic fingerprint labels")
	cmd.Flags().StringVar(&fingerprint, "fingerprint", "", "Drain cluster fingerprint ID")
	cmd.Flags().StringVar(&pattern, "pattern", "", "Normalized error pattern used for semantic fallback search")
	cmd.Flags().BoolVar(&semantic, "semantic", true, "Fall back to gh search issues --search-type semantic on label miss")
	cmd.Flags().IntVar(&semanticLimit, "semantic-limit", 5, "Maximum semantic search candidates to return")
	_ = cmd.MarkFlagRequired("repo")
	return cmd
}
