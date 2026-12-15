package cmd

import (
	"encoding/json"

	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func newRenderCmd() *cobra.Command {
	var (
		titlePrefix  string
		labelPrefix  string
		labels       []string
		templateFile string
		slotPairs    []string
	)

	cmd := &cobra.Command{
		Use:   "render",
		Short: "Step 3: Render a GitHub issue from well-known slots and a template",
		Long: `Renders a deterministic issue title, Markdown body, and label set from
well-known slots (summary, fingerprint, pattern, source, environment, sample,
repro, expected, actual, notes, plus arbitrary extra key=value slots).`,
		Example: `  issue-tracking render \
    --title-prefix "[DLQ]" \
    --label-prefix "obs-v2" \
    --label bug \
    --slot fingerprint=4 \
    --slot pattern="invalid field <*>" \
    --slot source=worker \
    --slot repro="curl https://example.com"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			overrides, err := parseKVFlags(slotPairs)
			if err != nil {
				return err
			}
			customTmpl, err := loadTemplateFile(templateFile)
			if err != nil {
				return err
			}
			renderer, err := tracker.NewTemplateRenderer(titlePrefix, labelPrefix, labels, customTmpl)
			if err != nil {
				return err
			}
			slots := tracker.BuildSlots(tracker.Cluster{}, tracker.Config{}, overrides)
			issue, err := renderer.Render(slots)
			if err != nil {
				return err
			}
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(issue)
		},
	}

	cmd.Flags().StringVar(&titlePrefix, "title-prefix", "", "Optional title prefix (e.g. [DLQ])")
	cmd.Flags().StringVar(&labelPrefix, "label-prefix", "", "Prefix for deterministic fingerprint label")
	cmd.Flags().StringSliceVarP(&labels, "label", "l", nil, "Static labels to apply (repeatable)")
	cmd.Flags().StringVar(&templateFile, "template", "", "Optional path to custom Go text/template for the issue body")
	cmd.Flags().StringArrayVar(&slotPairs, "slot", nil, "Slot key=value pair (repeatable)")
	return cmd
}
