package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

func newDecorateCmd(deps Dependencies) *cobra.Command {
	var (
		issueURL      string
		projectOwner  string
		projectNumber int
		fieldPairs    []string
	)

	cmd := &cobra.Command{
		Use:   "decorate",
		Short: "Step 5: Add an existing issue URL to a GitHub Project v2 and set field values",
		Long: `Attaches a GitHub issue URL to a Project v2 via gh project item-add
and sets each --field Name=Value via gh project item-edit.`,
		Example: `  issue-tracking decorate \
    --url https://github.com/owner/repo/issues/42 \
    --project-owner my-org \
    --project-number 7 \
    --field Status="Needs Grooming" \
    --field Priority=P2`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			kv, err := parseKVFlags(fieldPairs)
			if err != nil {
				return err
			}
			fields := make([]tracker.ProjectFieldConfig, 0, len(kv))
			for _, pair := range fieldPairs {
				// Preserve flag order when editing multiple project fields.
				for k, v := range kv {
					if pair == k+"="+v {
						fields = append(fields, tracker.ProjectFieldConfig{Name: k, Value: v})
						delete(kv, k)
						break
					}
				}
			}
			for k, v := range kv {
				fields = append(fields, tracker.ProjectFieldConfig{Name: k, Value: v})
			}

			proj := &tracker.ProjectConfig{
				Owner:  projectOwner,
				Number: projectNumber,
				Fields: fields,
			}
			if err := tracker.DecorateProject(cmd.Context(), deps.Client, proj, issueURL); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "decorated %s on project %s/%d\n", issueURL, projectOwner, projectNumber)
			return err
		},
	}

	cmd.Flags().StringVar(&issueURL, "url", "", "GitHub issue URL to decorate (required)")
	cmd.Flags().StringVar(&projectOwner, "project-owner", "", "GitHub Project v2 owner login or @me (required)")
	cmd.Flags().IntVar(&projectNumber, "project-number", 0, "GitHub Project v2 number (required)")
	cmd.Flags().StringArrayVar(&fieldPairs, "field", nil, "Project field Name=Value to set (repeatable)")
	_ = cmd.MarkFlagRequired("url")
	_ = cmd.MarkFlagRequired("project-owner")
	_ = cmd.MarkFlagRequired("project-number")
	return cmd
}
