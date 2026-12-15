package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func newTrackCmd(deps Dependencies) *cobra.Command {
	var (
		configFile    string
		repo          string
		source        string
		env           string
		labelPrefix   string
		titlePrefix   string
		labels        []string
		templateFile  string
		stateFile     string
		saveState     bool
		jsonl         bool
		messageField  string
		semantic      bool
		semanticLimit int
		commentOnHit  bool
		dryRun        bool
		slotPairs     []string
	)

	cmd := &cobra.Command{
		Use:   "track",
		Short: "Steps 1–5: Classify stream, deduplicate, render, file via gh, and optionally decorate",
		Long: `Runs the complete 5-step issue-tracking pipeline from stdin:
  1. Classify error stream into Drain clusters
  2. Search configured repo (100% fingerprint label match, optional semantic fallback)
  3. Render issue from template + well-known slots
  4. File new issues via gh issue create (skipped on --dry-run or existing hit)
  5. Optionally decorate with GitHub Project v2 and configured field values

Outputs one TrackOutcome JSON object per cluster (JSONL).`,
		Example: `  # Dry-run from an error stream with YAML config
  cat errors.log | issue-tracking track --config ./example-config.yaml --dry-run

  # File and decorate issues from JSONL with persisted Drain state
  cat dlq.jsonl | issue-tracking track \
    --config ./example-config.yaml \
    --jsonl --message-field error \
    --state ./drain-state.json --save-state`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := resolveTrackConfig(cmd, configFile, tracker.Config{
				Repo:           repo,
				Source:         source,
				Environment:    env,
				LabelPrefix:    labelPrefix,
				TitlePrefix:    titlePrefix,
				Labels:         labels,
				TemplateFile:   templateFile,
				SemanticSearch: semantic,
				SemanticLimit:  semanticLimit,
				CommentOnHit:   commentOnHit,
				DryRun:         dryRun,
			})
			if err != nil {
				return err
			}
			if strings.TrimSpace(cfg.Repo) == "" {
				return fmt.Errorf("repo is required (set --repo or repo in --config)")
			}

			overrides, err := parseKVFlags(slotPairs)
			if err != nil {
				return err
			}
			customTmpl, err := loadTemplateFile(cfg.TemplateFile)
			if err != nil {
				return err
			}
			clf, err := loadOrNewClassifier(stateFile)
			if err != nil {
				return err
			}
			clusters, err := tracker.ClassifyStream(cmd.Context(), cmd.InOrStdin(), clf, jsonl, messageField)
			if err != nil {
				return err
			}
			if saveState && stateFile != "" {
				if err := saveClassifier(clf, stateFile); err != nil {
					return err
				}
			}

			renderer, err := tracker.NewTemplateRenderer(cfg.TitlePrefix, cfg.LabelPrefix, cfg.Labels, customTmpl)
			if err != nil {
				return err
			}
			trk, err := tracker.NewTracker(cfg, clf, deps.Client, renderer)
			if err != nil {
				return err
			}
			outcomes, err := trk.TrackClusters(cmd.Context(), clusters, overrides)
			if err != nil {
				return err
			}
			return writeJSONL(cmd.OutOrStdout(), outcomes)
		},
	}

	cmd.Flags().StringVarP(&configFile, "config", "c", "", "Path to YAML config file (optional)")
	cmd.Flags().StringVarP(&repo, "repo", "R", "", "Target GitHub repository (owner/repo)")
	cmd.Flags().StringVar(&source, "source", "", "Default source slot")
	cmd.Flags().StringVar(&env, "env", "", "Default environment slot")
	cmd.Flags().StringVar(&labelPrefix, "label-prefix", "", "Prefix for deterministic fingerprint labels")
	cmd.Flags().StringVar(&titlePrefix, "title-prefix", "", "Optional issue title prefix")
	cmd.Flags().StringSliceVarP(&labels, "label", "l", nil, "Static labels to apply (repeatable)")
	cmd.Flags().StringVar(&templateFile, "template", "", "Path to custom Go text/template for issue body")
	cmd.Flags().StringVar(&stateFile, "state", "", "Path to Drain state JSON file")
	cmd.Flags().BoolVar(&saveState, "save-state", false, "Persist updated Drain state back to --state")
	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Parse stdin as JSONL StreamItem records")
	cmd.Flags().StringVar(&messageField, "message-field", "", "JSON field containing the error message when --jsonl is set")
	cmd.Flags().BoolVar(&semantic, "semantic", false, "Enable semantic fallback search via gh search issues --search-type semantic")
	cmd.Flags().IntVar(&semanticLimit, "semantic-limit", 5, "Maximum semantic search candidates")
	cmd.Flags().BoolVar(&commentOnHit, "comment-on-hit", false, "Add a recurrence comment when an exact fingerprint issue already exists")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Classify, search, and render without creating or decorating issues")
	cmd.Flags().StringArrayVar(&slotPairs, "slot", nil, "Slot override key=value (repeatable)")
	return cmd
}

func resolveTrackConfig(cmd *cobra.Command, configFile string, flagCfg tracker.Config) (tracker.Config, error) {
	var cfg tracker.Config
	if strings.TrimSpace(configFile) != "" {
		loaded, err := tracker.LoadConfig(configFile)
		if err != nil {
			return tracker.Config{}, err
		}
		cfg = loaded
	}
	overrideString := func(flagName string, dst *string, val string) {
		if cmd.Flags().Changed(flagName) {
			*dst = val
		}
	}
	overrideString("repo", &cfg.Repo, flagCfg.Repo)
	overrideString("source", &cfg.Source, flagCfg.Source)
	overrideString("env", &cfg.Environment, flagCfg.Environment)
	overrideString("label-prefix", &cfg.LabelPrefix, flagCfg.LabelPrefix)
	overrideString("title-prefix", &cfg.TitlePrefix, flagCfg.TitlePrefix)
	overrideString("template", &cfg.TemplateFile, flagCfg.TemplateFile)
	if cmd.Flags().Changed("label") {
		cfg.Labels = flagCfg.Labels
	}
	if cmd.Flags().Changed("semantic") {
		cfg.SemanticSearch = flagCfg.SemanticSearch
	}
	if cmd.Flags().Changed("semantic-limit") {
		cfg.SemanticLimit = flagCfg.SemanticLimit
	}
	if cmd.Flags().Changed("comment-on-hit") {
		cfg.CommentOnHit = flagCfg.CommentOnHit
	}
	if cmd.Flags().Changed("dry-run") {
		cfg.DryRun = flagCfg.DryRun
	}
	return cfg, nil
}
