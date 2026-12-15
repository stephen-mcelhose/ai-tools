package drain

import (
	"context"
	"fmt"
	"io"

	drainlib "github.com/stephen-mcelhose/drain-go"

	"github.com/stephen-mcelhose/ai-tools/github/issue-tracking/internal/tracker"
)

// DefaultConfig returns a Drain configuration with common variable masks
// (UUIDs and ISO-8601 timestamps) so dynamic IDs collapse cleanly.
func DefaultConfig() drainlib.Config {
	return drainlib.Config{
		Masks: []drainlib.Mask{
			{
				Name:    "UUID",
				Pattern: `[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`,
			},
			{
				Name:    "TIMESTAMP",
				Pattern: `\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})`,
			},
		},
	}
}

// Classifier adapts drain-go to tracker.Classifier with JSON state persistence.
type Classifier struct {
	parser *drainlib.Parser
}

// New constructs a Drain Classifier. Zero-valued cfg receives drain-go defaults.
func New(cfg drainlib.Config) (*Classifier, error) {
	p, err := drainlib.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("drain: new parser: %w", err)
	}
	return &Classifier{parser: p}, nil
}

// Load restores a previously serialized Drain Classifier from r.
func Load(r io.Reader) (*Classifier, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("drain: read state: %w", err)
	}
	p, err := drainlib.Load(data)
	if err != nil {
		return nil, fmt.Errorf("drain: load state: %w", err)
	}
	return &Classifier{parser: p}, nil
}

// Classify trains Drain on message and returns its cluster fingerprint and template.
func (c *Classifier) Classify(_ context.Context, message string) (tracker.ClassificationResult, error) {
	r := c.parser.Train(message)
	return tracker.ClassificationResult{
		Fingerprint: fmt.Sprintf("%d", r.ClusterID),
		Pattern:     r.Template,
		IsNovel:     r.Change == drainlib.ClusterCreated,
	}, nil
}

// Save writes serialized Drain state JSON to w.
func (c *Classifier) Save(w io.Writer) error {
	data, err := c.parser.Serialize()
	if err != nil {
		return fmt.Errorf("drain: serialize state: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("drain: write state: %w", err)
	}
	return nil
}
