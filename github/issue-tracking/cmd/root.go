package cmd

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/drain"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/gh"
	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

// Dependencies allows injecting a fake IssueClient in tests.
type Dependencies struct {
	Client tracker.IssueClient
}

// NewRootCmd builds the root Cobra command for issue-tracking.
func NewRootCmd(deps Dependencies) *cobra.Command {
	if deps.Client == nil {
		deps.Client = gh.NewClient(nil)
	}
	root := &cobra.Command{
		Use:   "issue-tracking",
		Short: "Classify error streams with Drain and track deduplicated GitHub issues via gh",
		Long: `issue-tracking compacts raw error streams into stable Drain fingerprints,
checks a configured GitHub repository for existing issues (100% exact fingerprint
label match, optional semantic search fallback), renders slot-based issue templates,
files via gh issue create, and optionally decorates GitHub Projects v2 fields.`,
	}
	root.AddCommand(
		newClassifyCmd(),
		newSearchCmd(deps),
		newRenderCmd(),
		newTrackCmd(deps),
		newDecorateCmd(deps),
	)
	return root
}

// Execute runs the root command with default production dependencies.
func Execute() error {
	return NewRootCmd(Dependencies{}).Execute()
}

func loadOrNewClassifier(stateFile string) (*drain.Classifier, error) {
	if strings.TrimSpace(stateFile) == "" {
		return drain.New(drain.DefaultConfig())
	}
	f, err := os.Open(stateFile)
	if err != nil {
		if os.IsNotExist(err) {
			return drain.New(drain.DefaultConfig())
		}
		return nil, fmt.Errorf("open drain state %q: %w", stateFile, err)
	}
	defer f.Close()
	return drain.Load(f)
}

func saveClassifier(clf *drain.Classifier, stateFile string) error {
	if strings.TrimSpace(stateFile) == "" {
		return nil
	}
	f, err := os.Create(stateFile)
	if err != nil {
		return fmt.Errorf("create drain state %q: %w", stateFile, err)
	}
	if err := clf.Save(f); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func loadTemplateFile(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read template %q: %w", path, err)
	}
	return string(data), nil
}

func parseKVFlags(pairs []string) (map[string]string, error) {
	if len(pairs) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(pairs))
	for _, pair := range pairs {
		k, v, ok := strings.Cut(pair, "=")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("expected key=value, got %q", pair)
		}
		out[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	return out, nil
}

func writeJSONL[T any](w io.Writer, items []T) error {
	enc := json.NewEncoder(w)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}
	return nil
}
