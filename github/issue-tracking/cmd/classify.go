package cmd

import (
	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func newClassifyCmd() *cobra.Command {
	var (
		jsonl        bool
		messageField string
		stateFile    string
		saveState    bool
	)

	cmd := &cobra.Command{
		Use:   "classify",
		Short: "Step 1: Compact a stream of error messages into Drain clusters (JSONL)",
		Long: `Reads raw error lines (or JSONL records with --jsonl) from stdin,
trains Drain to assign stable cluster fingerprints, and writes compacted
Cluster JSONL records to stdout.`,
		Example: `  # Plain error log lines
  cat errors.log | issue-tracking classify --state ./drain-state.json --save-state

  # JSONL stream with an "error" field
  cat dlq.jsonl | issue-tracking classify --jsonl --message-field error`,
		RunE: func(cmd *cobra.Command, _ []string) error {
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
			return writeJSONL(cmd.OutOrStdout(), clusters)
		},
	}

	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Parse stdin as JSONL StreamItem records instead of plain lines")
	cmd.Flags().StringVar(&messageField, "message-field", "", "JSON field name containing the error message when --jsonl is set (defaults to message, then error)")
	cmd.Flags().StringVar(&stateFile, "state", "", "Path to Drain state JSON file (loaded if present)")
	cmd.Flags().BoolVar(&saveState, "save-state", false, "Persist updated Drain state back to --state")
	return cmd
}
